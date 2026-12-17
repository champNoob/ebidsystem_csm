# 在线证券交易系统

基于 Go、Gin 和 MySQL 的证券交易后端。支持注册、登录、限价下单、撤单、订单查询和管理看板。撮合引擎按证券代码维护内存订单簿，按价格优先、同价按入队顺序撮合。成交通过后台监听器异步写入 MySQL。

## 本地运行

1. 准备 Go 1.24.1 或兼容版本、MySQL 和 Redis。
2. 在空的开发库执行[数据库初始化 SQL](docs/architecture/local-development.md#schema)，修改 [配置文件](internal/config/config.yaml)中的连接配置。MySQL DSN 需要包含 `parseTime=true`，服务启动时会检查 Redis 连接。
3. 在仓库根目录运行以下 PowerShell 命令。若需在重启后继续使用旧令牌，请复用同一密钥。

```powershell
$key = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($key)
$rng.Dispose()
$env:JWT_SECRET = [Convert]::ToBase64String($key)
go run ./cmd/server
```

另开终端执行 `Invoke-RestMethod http://localhost:8080/health`，应返回 `status: ok`。之后可按[接口文档](docs/interfaces/2frontend.md)注册、登录和下单。

前端位于同级目录 `ebidsystem_frontend`。在前端目录执行 `npm ci`，再运行 `npm run dev -- --host localhost --port 5173 --strictPort`，打开 `http://localhost:5173`。

## 代码导航

| 路径 | 职责 |
| --- | --- |
| `cmd/server` | 初始化依赖、恢复活跃订单、启动 HTTP 服务 |
| `internal/api`、`internal/middleware/auth` | 路由、参数绑定、JWT 与角色校验 |
| `internal/service` | 业务规则、订单操作、消费撮合事件 |
| `internal/matching` | 证券代码分流、订单簿与撮合事件 |
| `internal/repository/mysql` | 订单及成交持久化、恢复查询与统计 |
| `test/stress` | 撮合压力测试 |

## 验证

```powershell
go test ./...
go vet ./...
```

设置 `TEST_MYSQL_DSN` 后才会运行 MySQL 集成测试。测试会删除并重建库中的订单、成交和撮合事件表，请使用专用测试库。详见[本地开发与验证](docs/architecture/local-development.md)。

## 文档

- [当前 HTTP 接口](docs/interfaces/2frontend.md)
- [本地开发与验证](docs/architecture/local-development.md)
- [分层依赖图](docs/architecture/dependency.puml)与[请求流程图](docs/architecture/request-flow.puml)
- [撮合设计演进](docs/architecture/matching/)与[历史版本记录](docs/versions/master_versions.md)
