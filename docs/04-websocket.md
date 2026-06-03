# WebSocket

Yumi 提供两个 WebSocket 端点：

| 端点 | 鉴权 | 用途 |
|------|------|------|
| `/ws/public` | API token（任意有效 token） | 浏览器订阅实时状态 |
| `/ws/agent` | API token + `agent:connect`（或 `full` 类型兜底） | Agent 上报指标、接收 ping 任务 |

均通过 `?token=ym_xxx` 查询参数携带 token。鉴权失败立即返回 401，不升级 WebSocket。

## 消息封装

所有消息形如：

```json
{ "type": "<message_type>", "payload": { ... } }
```

`type` 常量定义在 [model/models.go](../backend/server/model/models.go) 末尾。

## `/ws/public` — 公开实时状态

接入后，服务端会在以下时机推送 `status_update`：

- 当前在线 Agent 列表变更（连接 / 断连）
- 任意 Agent 上报新一轮指标
- 任意 Agent 上报 ping 结果

**载荷与 `GET /api/public/status` 字段完全一致**，浏览器一次性接住即可：

```json
{
  "type": "status_update",
  "payload": {
    "agents": [
      { "id": 1, "name": "tokyo-1", "status": "online", "cpu_percent": 12.4, ... }
    ]
  }
}
```

公开连接的服务端心跳：

- 服务端每 30s 发送 WebSocket Ping 帧
- 60s 未收到客户端 Pong 即关闭
- 客户端无需主动发送任何消息，写入会被丢弃

### 浏览器示例

```javascript
const ws = new WebSocket(`wss://api.pawn.eu.org/ws/public?token=${TOKEN}`);
ws.onmessage = (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.type === 'status_update') render(msg.payload.agents);
};
```

如需断线重连，建议指数退避（1s → 30s）+ 最多 retry 5 次后回退到 `GET /api/public/status` 轮询。

## `/ws/agent` — Agent 上报通道

仅供 Yumi Agent 程序使用，第三方一般不会直接连这条通道。完整协议见 [08-agent-protocol.md](./08-agent-protocol.md)。

要点：

- 升级后 Agent **必须**在 60s 内发送 `agent_hello`，否则连接被关闭
- 服务端响应 `auth_ok` + 当前 ping 目标快照（`ping_targets`）
- 服务端每 30s 发送 WS Ping，60s 未收到 Pong 强制下线
- 单一 `agent_id` 同时只能连接一次，后到的连接会驱逐旧连接
- 消息上限 64 KB

## 错误处理

| 现象 | 触发 |
|------|------|
| HTTP 401 在升级前 | token 缺失 / 无效 |
| HTTP 403 在升级前 | token 缺少 `agent:connect`（仅 `/ws/agent`） |
| 连接静默关闭 | hello 消息超时、心跳超时、消息过长 |

发布事件 `agent.online` / `agent.offline` 同时也会通过 [Webhook](./05-webhooks.md) 推送，两条通道互为补充。
