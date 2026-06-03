# JSON-RPC 2.0

端点：`POST /api/v1/rpc/`（也可向任意未匹配路径 POST，会被 NoRoute 兜底转发）

## 鉴权

API token 通过以下任一方式：

- `Authorization: Bearer ym_xxx`
- `?token=ym_xxx`

每个方法对应一个 capability，调用方 token 必须命中。错误时返回 `code: 102 PermissionDenied`。

## 请求 / 响应

请求体严格遵循 JSON-RPC 2.0：

```json
{
  "jsonrpc": "2.0",
  "method": "yumi.kv.get",
  "params": { "key": "demo" },
  "id": 1
}
```

成功响应：

```json
{
  "jsonrpc": "2.0",
  "result": { "key": "demo", "value": "..." },
  "id": 1
}
```

错误响应：

```json
{
  "jsonrpc": "2.0",
  "error": { "code": 108, "message": "Invalid input: expected params {\"key\":\"...\"}" },
  "id": 1
}
```

## 错误码

源自 [api/handlers.go](../backend/server/api/handlers.go) 的 `yumiErrorCodes` 表：

| 代码 | 类型 | 说明 |
|------|------|------|
| 101 | ParseError / SerializationError / IoError | 请求体或参数无法解析 |
| 102 | PermissionDenied | Token 缺失、无效或缺少 capability |
| 103 | DatabaseError | 后端数据库错误 |
| 108 | InvalidInput | 参数缺失或不合法 |
| 999 | MethodNotFound / Other | 未知方法或运行期错误 |

## 方法目录

| 方法 | Capability | 说明 |
|------|-----------|------|
| `yumi.server.hello` | — | 健康检查，返回 `server_uuid` 与 `version` |
| `yumi.kv.get` | `kv:read` | 读 KV（按 token 自动加 `tenant:<id>:` 前缀） |
| `yumi.kv.set` | `kv:write` | 写 KV |
| `yumi.worker.run` | `worker:run` | 临时执行 JS 脚本，返回值 + 日志 |
| `yumi.nodes.list` | `nodes:read` 或 `public:read` | 节点列表 + 最新指标 |
| `yumi.nodes.metrics` | `metrics:read` / `nodes:read` / `public:read` | 单节点指标历史 |
| `yumi.ping.list` | `ping:read` 或 `public:read` | Ping target 列表 |
| `yumi.ping.results` | `ping:read` 或 `public:read` | Ping 历史结果 |

未列出的方法名会被路由到默认分支并要求 `admin` capability，避免无意暴露。

### 自描述

```bash
curl -H "Authorization: Bearer ym_xxx" \
  https://api.pawn.eu.org/api/v1/rpc/methods
```

返回当前 token 视角下的方法清单（含 `available` 字段），可直接用来生成客户端 stub：

```json
{
  "jsonrpc_version": "2.0",
  "server_uuid": "...",
  "methods": [
    {"method": "yumi.kv.get", "capability": "kv:read", "description": "...", "available": true},
    {"method": "yumi.worker.run", "capability": "worker:run", "description": "...", "available": false}
  ]
}
```

## 参数与返回值

### `yumi.server.hello`

无参数。

```json
{ "result": { "server_uuid": "<32 hex>", "version": "v1.0" } }
```

### `yumi.kv.get` / `yumi.kv.set`

```json
// kv.get
{ "method": "yumi.kv.get", "params": { "key": "session:42" } }
// → { "result": { "key": "session:42", "value": "..." } }

// kv.set
{ "method": "yumi.kv.set", "params": { "key": "session:42", "value": "json string" } }
// → { "result": "success" }
```

KV 命名空间由 token id 自动加前缀，**不同 token 之间相互隔离**，不能跨 token 访问。

### `yumi.worker.run`

```json
{
  "method": "yumi.worker.run",
  "params": { "script": "return yumi.now() + ':' + yumi.kvGet('foo');" }
}
```

```json
{
  "result": {
    "value": "1717142400000:bar",
    "logs": "[log] hello\n"
  }
}
```

完整运行时见 [06-workers.md](./06-workers.md)。

### `yumi.nodes.list`

无参数。返回每个节点的基本信息 + 最新一次指标。

```json
{
  "result": {
    "nodes": [
      {
        "id": 1, "uuid": "...", "name": "tokyo-1", "hostname": "tk1.example",
        "status": "online", "os": "linux", "arch": "amd64",
        "country": "JP", "region": "Tokyo",
        "group": "asia", "tags": "tokyo,prod",
        "last_seen": "2026-05-31T08:00:00Z",
        "metrics": { "cpu_percent": 12.4, "memory_percent": 38.1, ... }
      }
    ]
  }
}
```

### `yumi.nodes.metrics`

```json
{ "method": "yumi.nodes.metrics", "params": { "agent_id": 1, "limit": 100 } }
```

`limit` 默认 100，最大 1000。

### `yumi.ping.list` / `yumi.ping.results`

```json
{ "method": "yumi.ping.list" }
{ "method": "yumi.ping.results", "params": { "target_id": 5, "limit": 50 } }
```

`limit` 默认 50，最大 500。

## 客户端示例

```javascript
async function rpc(method, params) {
  const r = await fetch('https://api.pawn.eu.org/api/v1/rpc/', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${process.env.YUMI_TOKEN}`,
    },
    body: JSON.stringify({ jsonrpc: '2.0', method, params, id: 1 }),
  });
  const j = await r.json();
  if (j.error) throw new Error(`${j.error.code}: ${j.error.message}`);
  return j.result;
}

const { nodes } = await rpc('yumi.nodes.list', {});
```
