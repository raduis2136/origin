# Radius

Radius 是一个生产级 Gin Web 脚手架，内置 JWT 认证、MySQL、Redis、GORM、sqlx、Zap 日志、请求日志、统一响应和优雅关闭。

## 目录结构

```text
cmd/server              应用入口
internal/config         YAML 配置加载
configs/config.example.yaml     默认 YAML 配置文件
internal/bootstrap      应用装配
internal/router         路由注册
internal/handler        HTTP 处理层
internal/service        业务逻辑层
internal/repository     数据访问层，默认使用 GORM
internal/model          GORM 模型
internal/middleware     Gin 中间件
pkg/database            MySQL / Redis 初始化
pkg/jwtx                JWT 工具
pkg/logger              日志初始化
pkg/response            统一响应
migrations/schema.sql          手写 SQL 建表脚本
```

## 快速启动

```bash
docker compose up -d
go mod tidy
mysql -h 127.0.0.1 -P 3306 -uroot -ppassword radius < migrations/schema.sql
make run
```

默认读取配置文件：

```text
configs/config.example.yaml
```

如需指定其他配置文件，可设置：

```bash
CONFIG_FILE=configs/config.prod.example.yaml go run ./cmd/server
```

## 本地热重启开发

本项目已内置 Air 配置，开发时可使用热重启模式。首次使用先安装 Air：

```bash
go install github.com/air-verse/air@latest
```

确保 `$(go env GOPATH)/bin` 已加入 `PATH` 后，启动开发服务：

```bash
make dev
```

`make dev` 会监听 `.go`、`.yaml`、`.yml`、`.toml` 文件变化，自动重新编译并重启服务。默认使用 `configs/config.example.yaml`，如需指定配置文件：

```bash
CONFIG_FILE=configs/config.test.yaml make dev
```

## 数据访问方式

当前脚手架同时支持两种数据库访问方式，默认使用 GORM，sqlx 作为复杂手写 SQL 的补充：

- `App.DB *gorm.DB`：默认数据访问方式，适合标准团队协作、常规 CRUD、简单关联和快速业务开发。
- `App.SQLXDB *sqlx.DB`：按需使用，适合复杂 JOIN、报表统计、批量操作和性能敏感的手写 SQL。

用户认证模块默认使用 `NewUserRepository(db)`，即通过 GORM 访问数据库。若某个业务场景需要手写 SQL，可单独在对应 repository 中注入 `*sqlx.DB` 并编写局部 sqlx 查询。

## 日志配置

本地开发默认输出到控制台，直接通过 `make dev`、`make run` 或 `go run ./cmd/server` 查看日志。

生产环境可在配置文件中指定写入文件：

```yaml
log:
  level: info
  format: json
  output: file
  file: logs/app.log
  max_size: 100      # 单个日志文件最大 100MB
  max_backups: 7     # 最多保留 7 个历史文件
  max_age: 30        # 最多保留 30 天
  compress: true     # 历史日志 gzip 压缩
```

`log.output` 支持：

- `stdout`：输出到控制台，适合本地开发和容器日志采集。
- `file`：输出到日志文件，适合普通服务器部署。
- `both`：同时输出到控制台和日志文件。

日志目录会在应用启动时自动创建，`logs/` 已在 `.gitignore` 中忽略。生产环境写文件时会自动按大小切割日志。

## JWT 配置

认证接口返回 access token 和 refresh token：

- access token：用于访问业务接口，默认有效期 7 天。
- refresh token：用于刷新 token，默认有效期 1 个月。

当前 refresh token 不落 Redis / DB，是无状态 JWT。这样实现简单，但服务端无法主动吊销未过期的 refresh token。

```yaml
jwt:
  secret: change-this-to-a-strong-random-secret
  issuer: radius
  access_expires_in: 168h
  refresh_expires_in: 720h
```

## 接口示例

```bash
curl http://localhost:8080/healthz
curl -X POST http://localhost:8080/api/v1/auth/register -H 'Content-Type: application/json' -d '{"email":"demo@example.com","password":"12345678","nickname":"demo"}'
curl -X POST http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' -d '{"email":"demo@example.com","password":"12345678"}'
curl -X POST http://localhost:8080/api/v1/auth/refresh -H 'Content-Type: application/json' -d '{"refresh_token":"<refresh_token>"}'
curl http://localhost:8080/api/v1/profile -H 'Authorization: Bearer <access_token>'

# 帖子接口，均需要登录 access token，只能操作当前用户自己的帖子
curl -X POST http://localhost:8080/api/v1/posts -H 'Authorization: Bearer <access_token>' -H 'Content-Type: application/json' -d '{"title":"第一篇帖子","content":"帖子内容"}'
curl 'http://localhost:8080/api/v1/posts?page=1&page_size=10' -H 'Authorization: Bearer <access_token>'
curl http://localhost:8080/api/v1/posts/1 -H 'Authorization: Bearer <access_token>'
curl -X PUT http://localhost:8080/api/v1/posts/1 -H 'Authorization: Bearer <access_token>' -H 'Content-Type: application/json' -d '{"title":"更新后的标题","content":"更新后的内容"}'
curl -X DELETE http://localhost:8080/api/v1/posts/1 -H 'Authorization: Bearer <access_token>'
```

## 生产建议

- 本项目不使用 GORM AutoMigrate，数据库结构由 `migrations/schema.sql` 等手写 SQL 文件维护。
- 配置默认从 `configs/config.example.yaml` 读取，生产环境建议使用 `CONFIG_FILE` 指向独立配置文件，并妥善管理密钥。
- 复杂项目可按版本拆分 SQL，例如 `migrations/001_create_users.sql`、`migrations/002_create_orders.sql`。
- 日志本地默认输出到 stdout；生产环境可在 `configs/config.prod.example.yaml` 中配置 `log.output: file` 写入 `logs/app.log`，并自动进行日志切割。
- 可继续扩展 CORS、限流、链路追踪、Prometheus 指标、RBAC 权限模型。
