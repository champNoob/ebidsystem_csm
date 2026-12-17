# HTTP 接口

默认地址为 `http://localhost:8080`，浏览器跨域来源为 `http://localhost:5173`。所有 `/api` 路由需要 `Authorization: Bearer <token>`，`/api/admin` 另需 `admin` 角色。

## 用户与订单

| 方法与路径 | 输入 | 成功响应 |
| --- | --- | --- |
| `GET /health` | 无 | 200，`{"status":"ok"}` |
| `POST /users` | `username`、`password`、`role` | 201，`{"message":"user created"}` |
| `POST /login` | `username`、`password` | 200，`{"token":"..."}` |
| `GET /api/me` | 无 | 200，`id`、`username`、`role` |
| `POST /api/orders` | `symbol`、`type`、`side`、`price`、`quantity` | 201，`{"message":"order created"}` |
| `GET /api/orders` | 可选 `status` | 200，订单列表 |
| `POST /api/orders/:id/cancel` | 路径参数 `id` | 200，`{"message":"order canceled"}` |

注册角色为 `client`、`seller` 或 `trader`，密码长度为 8 至 50 字节。令牌有效期为 24 小时。

下单仅支持 `type=limit`，价格和数量须为正，数量为整数。`client` 只能买入，`seller` 只能卖出，`trader` 可买卖。

```json
{
  "symbol": "AAPL",
  "type": "limit",
  "side": "buy",
  "price": 150.5,
  "quantity": 10
}
```

订单列表支持 `status=current`（`pending`、`partial`）、`status=history`（`filled`、`cancelled`）和 `status=all`。管理员可查全部用户订单，`client` 和 `seller` 可查自己的订单。上述角色省略参数时查询权限范围内的所有状态。`trader` 可查全市场活跃订单，参数需省略或设为 `current`。

订单包含 `id`、`user_id`、`symbol`、`type`、`side`、`price`、`quantity`、`filled_quantity` 和 `status` 等字段。只有活跃订单可撤销，管理员可以撤销任意用户的活跃订单，其他交易角色仅可撤销自己的订单。

## 管理接口

| 方法与路径 | 用途 |
| --- | --- |
| `GET /api/admin/users/:id` | 查询用户 |
| `POST /api/admin/users/create` | 创建用户，请求体与注册相同 |
| `GET /api/admin/orders` | 分页查询，支持 `user_id`、`symbol`、`status`、`side`、`type`、`page`、`page_size` |
| `GET /api/admin/trades/recent` | 最近成交，支持 `limit` |
| `GET /api/admin/dashboard` | 全局汇总 |
| `GET /api/admin/dashboard/symbols` | 按证券代码统计 |
| `GET /api/admin/dashboard/order-status` | 按订单状态统计 |
| `GET /api/admin/dashboard/user-roles` | 按用户角色统计 |
| `GET /api/admin/dashboard/user-ranking` | 用户排行，支持 `limit` |
| `GET /api/admin/dashboard/trades/timeline` | 成交时间序列 |

业务和鉴权错误使用 HTTP 状态码及 JSON 字段 `code`、`message`。
