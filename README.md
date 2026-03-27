# go-server-template

一个基于 `pgx + 标准库 + yaml` 的 Go 服务模板。

## 特性

- 清晰分层：`app / config / domain / repository / service / transport`
- `config.yaml` / `config.local.yaml` / `config.production.yaml`
- PostgreSQL 连接与 SQL 迁移
- `healthz` 健康检查
- 一个最小示例模块 `articles`
- `air` 热更新支持

## 目录

```text
cmd/server/              # 服务入口
internal/app/            # 应用装配
internal/config/         # 配置加载
internal/domain/         # 领域模型
internal/repository/     # 数据访问
internal/service/        # 业务逻辑
internal/transport/http/ # HTTP 接口
sql/                     # SQL 迁移
```

## 配置

默认读取 `config.yaml`，也可以指定：

```bash
go run ./cmd/server --config config.local.yaml
```

关键字段：

- `database_url`
- `listen_addr`
- `public_api_base_url`

## 开发

安装依赖：

```bash
go mod tidy
```

直接运行：

```bash
go run ./cmd/server --config config.local.yaml
```

Air 热更新：

```powershell
go install github.com/air-verse/air@latest
.\run-air.ps1
```

## 常用命令

```bash
go build ./...
go test ./...
go fmt ./...
go vet ./...
```

## 默认接口

- `GET /healthz`
- `GET /api/v1/articles`
- `POST /api/v1/articles`
