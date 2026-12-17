# 本地开发与验证

服务优先读取 `internal/config/config.yaml`，随后查找工作目录中的 `config.yaml`。可用 `EBID_SERVER_ADDR`、`EBID_MYSQL_DSN` 和 `EBID_REDIS_ADDR` 覆盖监听地址、MySQL DSN 和 Redis 地址。签名密钥由环境变量 `JWT_SECRET` 提供，至少 32 字节。

<a id="schema"></a>

## 数据库初始化

在 MySQL 客户端选中空的本地开发库，再执行以下 SQL。已有数据库应先核对表结构和历史数据。

```sql
CREATE TABLE users (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(191) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(16) NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE orders (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    symbol VARCHAR(64) NOT NULL,
    `type` VARCHAR(16) NOT NULL DEFAULT 'limit',
    side VARCHAR(16) NOT NULL,
    price DECIMAL(18,4) NULL,
    quantity BIGINT NOT NULL,
    filled_quantity BIGINT NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL,
    KEY idx_orders_user_id (user_id),
    KEY idx_orders_status_created (status, created_at)
) ENGINE=InnoDB;

CREATE TABLE match_events (
    event_id VARCHAR(128) PRIMARY KEY,
    symbol VARCHAR(64) NOT NULL,
    buy_order_id BIGINT NOT NULL,
    sell_order_id BIGINT NOT NULL,
    quantity BIGINT NOT NULL,
    price DECIMAL(18,4) NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE trades (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    event_id VARCHAR(128) NOT NULL UNIQUE,
    symbol VARCHAR(64) NOT NULL,
    buy_order_id BIGINT NOT NULL,
    sell_order_id BIGINT NOT NULL,
    price DECIMAL(18,4) NOT NULL,
    quantity BIGINT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;
```

管理接口需要数据库中已有 admin 账户。可先在本地开发库注册专用账户，由数据库管理员将该账户角色设为 admin，随后重新登录。

## 验证

运行 go test ./... 和 go vet ./...。如需运行 MySQL 事务和幂等测试，将 TEST_MYSQL_DSN 指向专用测试库，再运行 go test -count=1 -v ./internal/repository/mysql。测试会删除并重建 orders、trades 和 match_events 表。

## 撮合与持久化

- 下单先写入 MySQL，再进入内存撮合队列。HTTP 成功表示已提交，成交结果随后由后台监听器保存。
- 撮合事件以 event_id 去重，事件记录、双方订单成交数量和成交记录在同一事务中写入。持久化失败目前只记录日志。
- 启动时按创建时间和订单 ID 恢复活跃订单的剩余数量。
- 并发下单与撤单存在时序问题，关闭服务时也可能有订单或事件尚未处理。当前实现适用于单实例开发环境。
