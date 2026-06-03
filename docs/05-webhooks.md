# Webhook 出站事件

Yumi 在系统内部发生关键事件时，会向已订阅的 HTTP 端点 POST JSON 载荷。第三方接收方负责验签、幂等去重、回 2xx。

## 工作机制

- 单 publisher 实例，4 个 worker goroutine，进程内队列容量 1024
- 入队非阻塞，**队列满时丢弃事件并写日志**（事件不会反压调用方）
- 每条事件交付超时 10s，最多 3 次尝试
- 重试间隔 500ms → 1500ms → 4500ms（指数 ×3）
- HTTP 4xx（非 408 / 429）视为客户端错误，不重试
- 每次尝试都会写 `webhook_deliveries` 表，可在仪表盘查询交付历史

实现见 [webhook/publisher.go](../backend/server/webhook/publisher.go)。

## 订阅管理

需要 JWT 登录态。

```bash
curl -X POST https://api.pawn.eu.org/api/webhooks \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "alertmanager",
    "url": "https://example.com/yumi-events",
    "events": ["agent.online", "agent.offline", "ping.up", "ping.down"],
    "enabled": true
  }'
```

响应：

```json
{
  "webhook": { "id": 7, "name": "alertmanager", "url": "...", "events": [...], "enabled": true, ... },
  "secret": "whsec_<64 hex>"
}
```

**`secret` 仅在创建时返回明文一次**。后续读接口和更新接口不会再返回，丢失只能删除重建。`events` 数组中包含 `"*"` 等同于订阅全部事件。

测试：

```bash
curl -X POST https://api.pawn.eu.org/api/webhooks/7/test \
  -H "Authorization: Bearer $JWT"
```

会立即向该订阅推送一条 `webhook.test` 事件。

## 请求格式

每次交付的 HTTP 请求形如：

```
POST <subscription.url>
Content-Type: application/json
User-Agent: Yumi-Webhook/1.0
X-Yumi-Event: agent.offline
X-Yumi-Event-Id: evt_<32 hex>
X-Yumi-Delivery-Attempt: 1
X-Yumi-Signature: sha256=<hex>

{
  "id": "evt_<32 hex>",
  "type": "agent.offline",
  "occured_at": "2026-05-31T08:00:00Z",
  "data": { "agent_id": 12, "hostname": "tk1.example", "reason": "heartbeat_timeout" }
}
```

接收方 ACK：返回 `2xx` 即视为成功；其他状态（含 408 / 429 / 5xx）会触发重试直到达到上限。

## 签名校验

`X-Yumi-Signature` 形如 `sha256=<hex>`，由订阅 secret 对**原始请求体**做 HMAC-SHA256 后 hex 编码。**禁止**先 JSON.parse 再签名，必须用原始字节。

### Node.js

```javascript
import crypto from 'crypto';

function verify(secret, rawBody, header) {
  if (!header) return false;
  const expected = header.replace(/^sha256=/, '');
  const want = crypto.createHmac('sha256', secret).update(rawBody).digest('hex');
  if (expected.length !== want.length) return false;
  return crypto.timingSafeEqual(Buffer.from(expected), Buffer.from(want));
}

// Express 必须用 raw body parser
app.post('/yumi-events', express.raw({ type: 'application/json' }), (req, res) => {
  if (!verify(process.env.YUMI_SECRET, req.body, req.header('X-Yumi-Signature'))) {
    return res.status(401).end();
  }
  const event = JSON.parse(req.body);
  // ... 业务处理
  res.status(200).end();
});
```

### Python

```python
import hmac, hashlib

def verify(secret: str, raw_body: bytes, header: str) -> bool:
    if not header:
        return False
    expected = header.removeprefix('sha256=')
    want = hmac.new(secret.encode(), raw_body, hashlib.sha256).hexdigest()
    return hmac.compare_digest(expected, want)
```

## 幂等去重

`X-Yumi-Event-Id` 全局唯一，建议接收方持久化已处理的 event_id 并设过期。同一事件可能因为重试到达多次。

## 事件目录

| 类型 | 触发 | data 字段 |
|------|------|----------|
| `agent.online` | Agent 首次连接或重连 | `agent_id`, `hostname` |
| `agent.offline` | Agent 主动断连 / 心跳超时 | `agent_id`, `hostname`, `reason` (`disconnect` 或 `heartbeat_timeout`) |
| `ping.up` | Ping target 从 down/unknown 转为 up | `agent_id`, `hostname`, `target_id`, `latency`, `error` |
| `ping.down` | Ping target 转为 down | `agent_id`, `hostname`, `target_id`, `latency`, `error` |
| `webhook.test` | 仪表盘"测试"按钮触发 | `subscription_id`, `message` |

> 重要：`ping.up` / `ping.down` 仅在 **(agent_id, target_id) 状态发生跳变**时触发，正常的周期性探测不会刷屏（[ws/hub.go pingState](../backend/server/ws/hub.go)）。

权威事件目录还可通过 `GET /api/public/capabilities` 中的 `webhook_events` 字段获取。

## 调试与运维

- `GET /api/webhooks/:id/deliveries?limit=100` — 最近交付记录（状态码、错误、尝试次数）
- 旧记录每小时清理一次，保留 7 天
- 队列丢弃日志：`[webhook] publish queue full, dropping event type=...`

## 安全建议

1. 接收端 URL 走 HTTPS
2. 在边缘（CDN / WAF）限制只允许 `User-Agent: Yumi-Webhook/*` 或固定 IP（如 Yumi 服务器 IP）
3. **始终**校验 `X-Yumi-Signature`，否则攻击者可伪造事件
4. 处理失败时返回 5xx 让 Yumi 重试，不要返回 200 后再异步处理
