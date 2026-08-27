# 数字证书资源生命周期与到期调度服务 项目文档

## 一、业务目标与真实使用者
本项目是面向企业运维与安全团队的纯后端 API 服务，使用 Go 实现，数据持久化采用 PostgreSQL。真实使用者包括：证书管理员（登记域名、提交签发请求、吊销证书）、安全运营人员（查看到期证书、处理续期计划）、值班工程师（接收续期提醒与轮换建议并执行轮换）、审计人员（按实体回放生命周期与变更记录）。核心目标：把分散的域名、签发请求、证书档案、到期窗口和续期动作统一管理，用状态机约束证书资源的申请、校验、签发、生效、临近到期与吊销全流程，依据生效时间与有效期自动计算到期窗口并生成续期提醒与轮换建议，所有变更留痕可审计。服务统一监听 8080 端口，提供 /healthz 健康检查，不依赖前端页面。

## 二、核心业务闭环
完整闭环为：登记域名 → 提交证书签发请求 → 校验域名格式、SAN 与有效期范围 → 校验通过进入待签发 → 签发生成证书档案（含 not_before、not_after、指纹、序列号）→ 到达生效时间进入生效态 → 后台到期扫描依据 not_after 与提前期计算到期窗口，进入临近到期态 → 生成续期计划（续期提醒与轮换建议）→ 人工或下游执行续期轮换，或对异常证书执行吊销 → 生命周期事件与审计日志全程留痕。非法请求（域名非法、SAN 非法、有效期越界、状态不允许）只记录留痕并返回明确错误码，不产生脏数据。

## 三、实体字段和关系
实体及关键字段如下：
domain 域名：id、name（FQDN，唯一）、owner_team、description、created_at、updated_at。
certificate_request 签发请求：id、domain_id、common_name、san（text[]）、validity_days、csr_pem、status、reject_reason、idempotency_key、requested_by、created_at、updated_at。
certificate 证书档案：id、request_id（唯一）、domain_id、serial_number、fingerprint_sha256、subject、san、issuer_cn、not_before、not_after、status、revoke_reason、revoked_at、created_at、updated_at。
lifecycle_event 生命周期事件：id、certificate_id、from_status、to_status、event_type、reason、actor、occurred_at、metadata（jsonb）。
audit_log 变更留痕：id、entity_type、entity_id、action、operator、before（jsonb）、after（jsonb）、request_id、created_at。
renewal_plan 续期计划：id、certificate_id、window_start、due_at、status（pending/reminded/rotated/dismissed）、strategy、rotation_reason、last_reminded_at、created_at、updated_at。
关系：domain 一对多 certificate_request；certificate_request 至多对应一个 certificate；certificate 一对多 lifecycle_event 与 renewal_plan；所有实体写操作同步产生 audit_log。

## 四、状态流转与约束
证书请求状态机：PENDING → VALIDATED → ISSUED；PENDING → REJECTED（校验失败终态）。VALIDATED → ISSUED 时创建 certificate 档案并计算 not_before/not_after。证书状态机：ISSUED → ACTIVE（到达 not_before，由调度或查询推进）→ EXPIRING（进入到期窗口，not_after 减提前期）→ REVOKED 或 EXPIRED；ACTIVE 与 EXPIRING 超过 not_after 后转 EXPIRED；ACTIVE/EXPIRING 可被手动 REVOKED。REVOKED 与 EXPIRED 为终态，不得再生成续期计划或重复吊销。约束：域名必须符合 FQDN 规则；SAN 为合法域名或 IP，不得包含非法通配与空格；有效期范围可配置，默认 1～397 天；同一 idempotency_key 幂等；吊销必须填写 revoke_reason 与 operator；已吊销证书不再进入到期扫描。

## 五、API 输入输出与错误语义
统一前缀 /api/v1，统一 JSON 请求与响应，错误体为 {code, message, request_id, details}。主要接口：
POST /domains 入参 {name, owner_team, description}，201 返回 {id, name, owner_team}；
GET /domains 支持分页，200 返回列表；
POST /certificates/requests 入参 {domain_id, common_name, san[], validity_days, csr_pem, idempotency_key, requested_by}，201 返回 {request_id, status}，重复幂等键返回 409；
GET /certificates 支持 status、domain_id、page、page_size 过滤，200 返回证书列表；
GET /certificates/{id} 返回单个证书档案；
GET /certificates/expiring?days=30 返回临近到期证书；
GET /certificates/{id}/renewal-plan 返回该证书续期计划；
POST /certificates/{id}/revoke 入参 {reason, operator}，200 返回吊销后状态；
GET /certificates/{id}/events?page=&page_size= 返回按时间正序的生命周期事件，支持审计回放；
GET /healthz 返回 200 与 {status:ok}。
错误语义：VALIDATION_ERROR 对应 400，NOT_FOUND 对应 404，INVALID_STATE 与 CONFLICT 对应 409，RATE_LIMITED 对应 429，INTERNAL 对应 500。非法请求写入 audit_log 留痕后立即返回明确错误码，不部分写入业务数据。

## 六、持久化与变更留存
使用 PostgreSQL，通过版本化 migration 建表与建索引：domain.name 唯一、certificate.request_id 唯一、certificate.serial_number 唯一、certificate.not_after 与 status 建组合索引以支撑到期扫描。所有写操作在事务内完成：业务行变更、lifecycle_event 插入、audit_log before/after 快照一次提交。失败校验也写 audit_log（action=validate_failed，before 为原始入参）。审计日志只追加不修改，保证回放顺序与真实性。到期扫描任务通过 job 记录保证幂等，避免重复生成续期计划。

## 七、模块边界
目录规划：cmd/server 负责入口与依赖装配、启动 HTTP 与后台任务；internal/config 负责环境变量与默认值；internal/httpapi 负责 router、handlers、middleware（request_id、错误包装、简单操作者解析）；internal/domain 定义实体、状态机与领域常量；internal/validation 负责域名、SAN、有效期、CSR 校验；internal/service 提供生命周期、到期窗口、续期计划、吊销等用例；internal/repository 定义接口并提供 PostgreSQL 实现；internal/scheduler 负责到期扫描后台任务；internal/audit 封装审计写入；migrations 保存 SQL。边界规则：handler 不直连数据库，只调用 service；service 只依赖 repository 接口；领域状态转换集中在 domain 包，禁止在 handler 内散落 if/else 改状态。所有生产代码必须被 API、业务服务、后台任务或启动路径真实调用，禁止空实现、无调用模块、无意义包装与复制粘贴。

## 八、关键测试
单元测试覆盖：状态机全部合法流转与非法流转拒绝；域名与 SAN 校验正反例；有效期边界（1 天、397 天、越界）；到期窗口计算（30 天提前期、跨月、刚好到期当天）；续期调度（窗口内只生成一次、已吊销/已过期不生成、幂等）；吊销语义（终态、重复吊销拒绝、原因必填）。集成测试覆盖：非法请求返回 400 且留痕；签发到生效到临近到期的全链路；审计回放顺序与 before/after 快照正确。测试代码不计入规模。

## 九、启动冒烟和验收场景
scripts/smoke_test.sh 真实启动服务：先编译二进制，用临时目录存放数据，后台启动进程，使用 trap 在退出时清理进程与临时数据；依次请求 /healthz 并确认 200，登记域名，提交签发请求，查询证书列表，查询到期窗口，执行吊销，确认事件回放，最后退出并验证进程被清理。验收场景：docker build 同时支持 linux/arm64 与 linux/amd64，Dockerfile 使用 EXPOSE 8080；服务监听 8080；健康检查返回成功；全生命周期可在单机跑通；最终交付的非测试 Go 源码严格大于 2000 行且小于 5000 行，非测试 .go 文件严格大于 20 个且小于 50 个。

## 十、初始核心版本计划（约 1600～2200 行、18～24 个生产 .go 文件）
初始版本代码量适中、完整可运行，不凑行数。范围包含：领域实体与状态机、域名/SAN/有效期校验、签发请求与证书服务、列表与到期查询、吊销与事件回放、PostgreSQL repository、HTTP API 与错误中间件、配置、入口、简单到期扫描（按需计算或单次 ticker）、migration、Dockerfile、smoke 脚本。预计约 19～22 个生产 .go 文件，例如 cmd/server/main.go、internal/config、internal/httpapi 的 router/handlers/errors/middleware、internal/domain 的 domain/certificate/event/status、internal/validation、internal/service 的 lifecycle/expiry/renewal/revoke、internal/repository 的 postgres/models、internal/scheduler、internal/audit。该阶段不实现通知、策略配置、统计、导入、鉴权等能力，保证每个文件都被真实调用。

## 十一、第一次业务扩写计划（约 2600～3800 行、28～40 个生产 .go 文件）
即使初始版本已达规模下限，也必须通过新增真实业务能力完成扩写，不靠一句话需求加行数凑数。新增能力包括：1）续期策略配置 CRUD，支持按团队/域名设置提前期与轮换建议规则，调度按策略生成计划；2）后台调度持久化与幂等，增加 job 表与单实例锁或 leader 选主，避免重复扫描；3）通知通道，DB 通知记录加真实 webhook 投递与重试，通知结果回写；4）证书导入，解析 PEM 提取序列号、指纹、not_before/not_after 并建档；5）到期聚合统计 API，按团队、状态、到期窗口聚合；6）审计回放增强，支持实体过滤、时间范围与分页；7）简单操作者 API key 鉴权并写入操作留痕；8）吊销原因枚举与 CRL 风格导出。每项均由 API、后台任务或启动路径真实调用。扩写后预计约 30～38 个生产 .go 文件，总量约 2600～3800 行，满足最终验收规模。

实施顺序建议：先完成初始核心版本并通过 smoke 与关键测试，再逐项扩写并同步补测试，确保每阶段可运行、无死代码。

代码质量与规模约束：不得用重复代码、死代码、空实现、无调用模块或无意义包装凑行数；每个生产文件、类型和函数都必须服务于文档中的真实业务路径，并由 API、业务服务、后台任务或启动流程实际使用。

本阶段最终提醒：只实现初始核心版本并按上面的初始规模分多轮、小批量写文件；不要尝试在单次响应中输出整个项目，最终交付规模留到第一次业务扩写。

## 十二、实现状态（截至第一次业务扩写完成）

初始核心版本与第一次业务扩写均已完成。当前交付规模：约 47 个非测试 .go 文件、非测试有效代码约 2800 行，满足「非测试 Go 源码 > 2000 且 < 5000 行、非测试 .go 文件 > 20 且 < 50 个」的验收约束。

已完成并通过 `go build ./...`、`go test -count=1 ./...`、`go vet ./...`：

- 领域实体与状态机（请求/证书/续期计划），含全部合法/非法流转
- 域名、SAN、有效期、CSR、PEM 证书解析校验
- 签发请求、证书签发、生效、临近到期、吊销、续期计划的完整用例
- 续期策略 CRUD（default/team/domain 三级作用域，调度按策略生成计划）
- 后台调度 job 表持久化 + 单实例锁幂等（expiry_scan / notification_dispatch）
- 通知通道：notification 表 + webhook 投递与重试 + 结果回写
- 证书导入：解析 PEM 提取序列号/指纹/not_before/not_after 并建档
- 到期聚合统计：按团队、状态、到期窗口聚合
- 审计回放增强：实体/动作/时间范围过滤 + 分页
- 操作者 API key 鉴权（X-API-Key，SHA-256 哈希存储，操作留痕）
- 吊销原因枚举（5 个合法值）与 CRL 风格导出

冒烟脚本 `scripts/smoke_test.sh` 覆盖健康检查、域名登记、签发、列表、到期查询、续期计划、吊销、事件回放、策略 CRUD、聚合统计、审计回放与 CRL 导出。
