# 快速开始与鉴权

## 鉴权机制

Yumi 同时支持三种凭证：

| 凭证 | 适用范围 | 携带方式 |
|------|---------|---------|
| **JWT** | 仪表盘登录态，管理 REST 接口 | `Authorization: Bearer <jwt>` |
| **API Token**（`ym_` 前缀） | 公开 REST、JSON-RPC、WS、Worker 拥有者 | `X-API-Token: ym_xxx` 或 `Authorization: Bearer ym_xxx` 或 `?token=ym_xxx` |
| **Webhook Secret**（`whsec_` 前缀） | Webhook 接收方校验入站请求 | 请求头 `X-Yumi-Signature: sha256=<hex>` |
| **Trigger Secret**（`trig_` 前缀） | HTTP Trigger 调用方签名请求 | 请求头 `X-Yumi-Signature: sha256=<hex>` |

JWT 通过 `POST /api/auth/login` 用户名密码登录后获得，有效期 24 小时，由 `YUMI_JWT_SECRET` 签发。

API Token 在仪表盘 Token 管理页面创建，由 `crypto/rand` 生成 32 字节并以 `ym_` 前缀的 hex 字符串呈现，**仅在创建响应中返回明文一次**。

## Token 类型与 Capability

代码中 token 同时带 `type`（`full` / `restricted`）和 `capabilities` 数组。**Capability 是更细粒度的权限，type 只作为兜底默认。**

- `full` 类型默认隐含 `["admin", "agent:connect"]`
- `restricted` 类型默认隐含 `["public:read", "kv:read"]`
- 创建 token 时可显式传 `capabilities`，覆盖默认值

匹配规则（[auth/capabilities.go](../backend/server/auth/capabilities.go)）：

1. 精确匹配
2. `admin` 视为通配，匹配任意 capability
3. `ns:*` 匹配同命名空间任意动作（如 `ping:*` 同时授予 `ping:read` 和 `ping:write`）

可用 capability 全集见 [09-capabilities.md](./09-capabilities.md)。

### 创建 Token

```bash
curl -X POST https://api.pawn.eu.org/api/tokens \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "status-page-prod",
    "type": "restricted",
    "capabilities": ["public:read"],
    "expires_in": 720
  }'
```

`expires_in` 单位为小时，0 或不传则永不过期。响应中的 `token.token` 是明文字符串，请立即保存。

### 查询所有 Capability

```bash
curl -H "Authorization: Bearer $JWT" \
  https://api.pawn.eu.org/api/tokens/capabilities
```

返回名称与人类可读描述（[handlers.go capabilityDescription](../backend/server/api/handlers.go)）。

## 公开访问的最小权限

浏览器端公开页与第三方状态聚合：建议用 `restricted` 类型 + `public:read` capability，绑定到指定 IP / 域名（CORS 由后端 `YUMI_ALLOW_ORIGINS` 控制）。当前生产环境的公开 token：

```
ym_7d25786ae0bf0d8b10d0ea112daa5517651a0aa784c79695acd1b75444a9e4b3
```

## 速率限制

公开接口走基于 token 的令牌桶（[middleware/capability.go](../backend/server/middleware/capability.go)）：

| 路由组 | 已认证 token | 匿名 IP |
|-------|--------------|--------|
| `/api/public/*` | 600 req/min（突发 120） | 150 req/min（突发 30） |
| `/api/v1/rpc` | 300 req/min（突发 60） | 75 req/min（突发 15） |
| `/api/triggers/:slug` | — | 120 req/min（突发 30） |

超出返回 `429 {"error":"rate limit exceeded"}`。

## CORS

`YUMI_ALLOW_ORIGINS` 默认为 `*`。生产环境若要限制来源，启动时设置该环境变量，多个值用逗号分隔。

## 通用错误格式

REST：

```json
{ "error": "human readable message" }
```

JSON-RPC：

```json
{ "jsonrpc": "2.0", "error": { "code": 102, "message": "Permission denied: ..." }, "id": 1 }
```

错误码定义见 [03-jsonrpc.md](./03-jsonrpc.md)。

## SDK / 代码生成

后端不提供官方语言 SDK。推荐流程：

1. `GET /api/public/openapi.json` 抓取最新 OpenAPI
2. 用 `openapi-generator` 生成所需语言客户端
3. JSON-RPC 用 `GET /api/v1/rpc/methods` 自描述生成 stub
4. Worker 脚本下载 [`/api/worker/yumi.d.ts`](../backend/server/api/worker_sdk_typings.go) 获得类型补全
