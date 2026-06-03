# Agent 接入协议

本文档面向**自行实现 Yumi Agent 客户端**的第三方。官方 Agent 实现位于 [`backend/agent/`](../backend/agent/)，本文档与其行为对齐。

## 鉴权与连接

WebSocket 端点：

```
wss://api.pawn.eu.org/ws/agent?token=<API_TOKEN>
```

Token 必须满足以下任一条件：

- `type == "full"`（向后兼容旧 token）
- 显式包含 capability `agent:connect`

任一不满足返回 `403 {"error":"token missing agent:connect capability"}`，连接不会升级。

## 握手流程

1. 客户端建立 WebSocket
2. 客户端 **必须立即**发送 `agent_hello` 消息
3. 服务端调用 `UpsertAgent`，按 `uuid` 复用或新建 Agent 行
4. 服务端回 `auth_ok`，载荷 `{ "agent_id": <int64> }`
5. 服务端紧接着推一条 `ping_targets`，附上当前所有 ping target 的简表

未在 60 秒内收到首条消息或首条消息类型不是 `agent_hello`，连接将被静默关闭。

### `agent_hello` 载荷

```json
{
  "type": "agent_hello",
  "payload": {
    "uuid": "550e8400-e29b-41d4-a716-446655440000",
    "name": "tokyo-1",
    "hostname": "tk1.example.com",
    "os": "linux",
    "arch": "amd64",
    "version": "1.0.3",
    "country": "JP",
    "region": "Tokyo"
  }
}
```

`uuid` 必须由 Agent 自身持久化（首次启动时生成并存盘）。**改 uuid 等于注册新 Agent**，旧记录会保留为离线节点。

## 心跳

- 服务端每 30s 发送 WebSocket Ping 帧
- Agent 收到 Pong handler 默认延长读 deadline 至 60s
- 60s 未收到 Pong 即被服务端踢下线，触发 `agent.offline` 事件
- 服务端**也接受**类型为 `pong` 的应用层消息（不强制）

任何消息上限 64 KB。

## 上行消息

### `metrics_push`

最常用的消息，建议每 5–30s 发送一次。

```json
{
  "type": "metrics_push",
  "payload": {
    "cpu_percent": 12.4,
    "memory_total": 8589934592,
    "memory_used": 3275268608,
    "memory_percent": 38.1,
    "disk_total": 107374182400,
    "disk_used": 23622320128,
    "disk_percent": 22.0,
    "network_rx": 12345678,
    "network_tx": 87654321,
    "uptime": 1234567,
    "load_1": 0.4,
    "load_5": 0.5,
    "load_15": 0.6
  }
}
```

服务端会：

1. 写入 `metrics` 表，附上服务端时间戳
2. 调用 `TouchAgent` 更新 `last_seen`
3. 回 `metrics_ack`（无 payload）确认
4. 通过 `BroadcastPublicStatus` 推送给所有 `/ws/public` 订阅方

字段单位见 [REST API 字段规范](./02-rest-api.md#字段规范)。`network_rx` / `network_tx` 是累计字节数，**不要差分**——服务端处理时序数据。

### `ping_result`

当 Agent 充当分布式 ping 探针时，把本地探测结果上报：

```json
{
  "type": "ping_result",
  "payload": {
    "agent_id": 12,
    "results": [
      { "target_id": 1, "success": true, "latency": 12.3 },
      { "target_id": 2, "success": false, "error": "i/o timeout" }
    ]
  }
}
```

服务端会：

1. 写入 `ping_results` 表，`source_name` 取 Agent hostname
2. 仅在 `(agent_id, target_id)` 状态发生跳变时发出 `ping.up` / `ping.down` Webhook（避免刷屏）
3. 推 `BroadcastPublicStatus`

`agent_id` 字段可省略——服务端总是用 WS 连接绑定的 agent id 覆盖。

## 下行消息

### `auth_ok`（一次）

握手成功的应答，载荷为 `{ "agent_id": <int64> }`。Agent 可以缓存这个 id 作为后续日志关联用。

### `ping_targets`（多次）

每次 ping 目标变更（增删改）时全量推送当前清单：

```json
{
  "type": "ping_targets",
  "payload": {
    "targets": [
      { "id": 1, "host": "example.com", "port": 443, "type": "tcp", "interval": 60, "timeout": 5 },
      { "id": 2, "host": "1.1.1.1", "port": 0, "type": "icmp", "interval": 30, "timeout": 3 }
    ]
  }
}
```

服务端也会每 60 秒重广播一次（[main.go](../backend/server/main.go) 中的 `BroadcastPingTargets` 循环），客户端可作幂等替换。

`type` 取值 `tcp` / `icmp`，单位说明：

- `interval` 秒，建议 ≥ 30
- `timeout` 秒，建议 ≤ 30
- `port` 仅 `tcp` 类型有效

### `metrics_ack`

收到 `metrics_push` 后的确认，无 payload。客户端可用来判断写入是否成功；错过 ack 不要立即重发，等下个周期。

## 完整最小客户端（伪代码）

```javascript
import WebSocket from 'ws';

const TOKEN = process.env.YUMI_TOKEN;
const UUID = loadOrCreateUUID();

const ws = new WebSocket(`wss://api.pawn.eu.org/ws/agent?token=${TOKEN}`);

ws.on('open', () => {
  ws.send(JSON.stringify({
    type: 'agent_hello',
    payload: {
      uuid: UUID,
      name: os.hostname(),
      hostname: os.hostname(),
      os: process.platform,
      arch: process.arch,
      version: '0.1.0',
    },
  }));
});

let myAgentId = 0;
let pingTargets = [];

ws.on('message', (raw) => {
  const msg = JSON.parse(raw);
  switch (msg.type) {
    case 'auth_ok':
      myAgentId = msg.payload.agent_id;
      startMetricsLoop();
      startPingLoop();
      break;
    case 'ping_targets':
      pingTargets = msg.payload.targets;
      break;
    case 'metrics_ack':
      break;
  }
});

function startMetricsLoop() {
  setInterval(() => {
    ws.send(JSON.stringify({
      type: 'metrics_push',
      payload: collectLocalMetrics(),
    }));
  }, 10_000);
}

function startPingLoop() {
  setInterval(async () => {
    const results = [];
    for (const t of pingTargets) {
      const r = await probe(t);
      results.push({ target_id: t.id, success: r.ok, latency: r.latency, error: r.error });
    }
    if (results.length) {
      ws.send(JSON.stringify({
        type: 'ping_result',
        payload: { agent_id: myAgentId, results },
      }));
    }
  }, 30_000);
}
```

## 注意事项

- **同一个 `uuid` 不能并发连接两次**。后到的连接会驱逐前者，前者会收到 close 帧
- 断线后建议指数退避（1s → 30s 上限）+ 抖动重连，**不要**重新生成 uuid
- 时间戳由服务端打，无需客户端发送
- 不要对 `network_*` 做差分——服务端的图表逻辑会自行处理
- 进程退出前主动 close，让服务端立即广播 `agent.offline`，否则要等 60s 心跳超时
