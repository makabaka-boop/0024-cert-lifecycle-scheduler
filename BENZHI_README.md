本项目是一个用 Go 编写的数字证书生命周期管理与到期调度后端服务，提供域名登记、证书签发、到期扫描、续期计划、吊销与审计回放等能力。

## 构建

```bash
go build ./...
```

## 运行

服务需要 PostgreSQL，先启动数据库，再运行服务。

```bash
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/certlifecycle?sslmode=disable'
go run ./cmd/server
```

服务监听 `8080` 端口，健康检查地址为 `/healthz`。

## 测试

```bash
go test ./...
./scripts/smoke_test.sh
```

## 评测镜像构建

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task            # 默认 linux/amd64
./build_benzhi_docker.sh my-go-task linux/arm64
docker run -it my-go-task
```
