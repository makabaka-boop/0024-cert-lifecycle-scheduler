# 数字证书资源生命周期与到期调度服务

面向企业运维与安全团队的纯后端 API 服务，使用 Go 实现，数据持久化采用 PostgreSQL。
统一监听 `8080` 端口并暴露 `/healthz` 健康检查，不依赖前端页面。

## 功能范围（第一次业务扩写）

初始核心能力：

- 登记域名、提交证书签发请求
- 域名/SAN/有效期/CSR 校验（非法请求留痕并返回明确错误码）
- 证书签发、生效、临近到期、吊销的完整状态机
- 到期窗口计算与续期计划生成
- 证书列表、到期查询、吊销、生命周期事件回放
- 全量写操作产生审计日志（`audit_log`）

第一次业务扩写新增：

- 续期策略 CRUD（按 default/team/domain 三级作用域配置提前期与轮换策略）
- 后台调度持久化与幂等（`job` 表 + 单实例锁，避免重复扫描）
- 通知通道（`notification` 表 + webhook 投递与重试，结果回写）
- 证书导入（解析 PEM 提取序列号、指纹、not_before/not_after 建档）
- 到期聚合统计 API（按团队、状态、到期窗口聚合）
- 审计回放增强（支持实体过滤、时间范围与分页）
- 操作者 API key 鉴权（写入审计留痕）
- 吊销原因枚举与 CRL 风格导出

## 目录结构

```
cmd/server         入口与依赖装配
internal/config    环境变量与默认值
internal/domain    实体、状态机与领域校验
internal/validation 域名/SAN/有效期/CSR 校验
internal/service   生命周期、到期窗口、续期、吊销等用例
internal/repository 持久化接口 + PostgreSQL 实现
internal/scheduler 到期扫描后台任务
internal/audit     审计写入封装
internal/httpapi   router/handlers/middleware/errors
migrations         版本化 SQL（0001_initial.up.sql）
scripts            冒烟脚本
```

## 快速开始

```bash
# 1. 启动 PostgreSQL
docker compose up -d db

# 2. 运行服务
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/certlifecycle?sslmode=disable'
go run ./cmd/server
```

或使用 docker compose 一键启动：

```bash
docker compose up --build
```

## API

统一前缀 `/api/v1`，JSON 请求与响应，错误体为 `{code, message, request_id, details}`。

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/domains` | 登记域名 |
| GET  | `/domains` | 分页列出域名 |
| POST | `/certificates/requests` | 提交签发请求 |
| GET  | `/certificates` | 证书列表（status/domain_id/分页） |
| GET  | `/certificates/{id}` | 单个证书 |
| GET  | `/certificates/expiring?days=30` | 临近到期证书 |
| GET  | `/certificates/{id}/renewal-plan` | 续期计划 |
| POST | `/certificates/{id}/revoke` | 吊销证书 |
| GET  | `/certificates/{id}/events` | 事件回放 |
| POST | `/certificates/import` | 从 PEM 导入证书 |
| GET  | `/certificates/crl` | CRL 风格吊销导出 |
| POST | `/certificates/{id}/notifications` | 创建续期通知 |
| POST | `/policies` | 创建续期策略 |
| GET  | `/policies` | 列出续期策略 |
| PUT  | `/policies/{id}` | 更新续期策略 |
| DELETE | `/policies/{id}` | 删除续期策略 |
| GET  | `/stats` | 到期聚合统计 |
| GET  | `/audit` | 审计回放（过滤/时间范围/分页） |
| POST | `/api-keys` | 创建操作者 API key |
| GET  | `/healthz` | 健康检查 |

## 测试

```bash
go test -count=1 ./...
./scripts/smoke_test.sh
```

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `HTTP_ADDR` | `:8080` | HTTP 监听地址 |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/certlifecycle?sslmode=disable` | 数据库连接串 |
| `DEFAULT_LEAD_DAYS` | `30` | 默认提前期（天） |
| `SCAN_INTERVAL` | `1m` | 到期扫描间隔 |

## 鉴权

当系统中存在至少一个 API key 时，所有变更类接口（登记域名、提交签发请求、吊销、导入、策略 CRUD、通知）要求携带 `X-API-Key` 请求头。使用 `POST /api/v1/api-keys` 创建 key，返回的明文 key 只展示一次。吊销原因必须为枚举值之一：`key_compromise`、`superseded`、`cessation_of_operation`、`affiliation_changed`、`privilege_withdrawn`。

## 构建镜像（多架构）

```bash
docker buildx build --platform linux/arm64,linux/amd64 -t certlifecycle .
```

Dockerfile 使用 `EXPOSE 8080`，同时支持 linux/arm64 与 linux/amd64。
