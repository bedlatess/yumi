# REST API

所有 REST 路径前缀为 `/api`。响应均为 `application/json; charset=utf-8`。

## 认证矩阵

| 路由组 | 认证 | 必需 capability |
|-------|------|----------------|
| `/api/server/info`、`/api/auth/*` | 无 | — |
| `/api/triggers/:slug` | 可选 HMAC | — |
| `/api/worker/yumi.d.ts` | 无 | — |
| `/api/public/*` | API token | `public:read` |
| `/api/agents/*`、`/api/users/*`、`/api/tokens/*`、`/api/site-settings`、`/api/oauth-admins/*`、`/api/stats`、`/api/webhooks/*`、`/api/worker/*`、`/api/telegram/*`、`/api/ping/*`、`/api/themes/*` | JWT | — |

> 管理路由当前以 JWT 登录态保护，capability 系统主要服务于 API token 的细粒度授权（公开接口 + JSON-RPC + Worker + Agent）。

## 公开接口 `/api/public/*`

第三方主要使用的接口集合，用 `restricted` token + `public:read` 即可访问。**完整 OpenAPI 请直接抓取 `GET /api/public/openapi.json`，下表只列要点。**

| 端点 | 用途 | 关键查询 |
|------|------|---------|
| `GET /api/public/bootstrap` | 主题、设置、状态、汇总、分组、标签一次返回 | — |
| `GET /api/public/status` | 当前所有节点的公开视图（CPU / 内存 / 磁盘 / 网络 / 延迟） | — |
| `GET /api/public/summary` | 节点数、可用率、平均负载、流量合计 | — |
| `GET /api/public/nodes` | 可过滤节点列表 | `status` `group` `tag` `search` |
| `GET /api/public/nodes/:id` | 单节点详情 + 该节点的公开 ping target 状态 | — |
| `GET /api/public/nodes/:id/metrics` | 节点指标历史（用于绘图） | `limit` |
| `GET /api/public/groups` `tags` `geo` | 分组、标签、地理聚合 | — |
| `GET /api/public/timeline` | 多节点指标时序 | `limit` `nodes` |
| `GET /api/public/site-settings` | 站点品牌、可见性、公告、自定义展示 | — |
| `GET /api/public/theme` `theme.css` `theme/schema` | 当前主题元数据、CSS 变量、主题 schema | — |
| `GET /api/public/capabilities` `openapi.json` | 自描述能力地图、OpenAPI | — |
| `GET /api/public/compat/:format` | 第三方仪表盘格式适配 | path: `komari`/`serverstatus`/`nezha`/`statuspage`/`upptime`/`uptime-kuma` |
| `GET /api/public/prometheus` | Prometheus 文本暴露 | — |
| `GET /api/public/ping` | 一次性公开 TCP 探测 | `host` `port` `timeout` |
| `GET /api/public/ping/targets` `ping/node` `ping/chart` | 公开 ping 目标、按节点视角、图表数据 | 见 OpenAPI |

### 示例：拉取节点状态

```bash
curl -H "X-API-Token: ym_xxx" \
  https://api.pawn.eu.org/api/public/status
```

```json
{
  "status": {
    "agents": [
      {
        "id": 1, "uuid": "...", "name": "tokyo-1", "hostname": "tk1.example",
        "status": "online", "os": "linux", "arch": "amd64",
        "country": "JP", "region": "Tokyo",
        "cpu_percent": 12.4, "memory_percent": 38.1,
        "memory_total": 8589934592, "memory_used": 3275268608,
        "disk_percent": 22.0, "network_rx": 12345, "network_tx": 67890,
        "latest_rtt": 1.2, "load_1": 0.4, "load_5": 0.5, "load_15": 0.6,
        "uptime": 12345678, "last_seen": "2026-05-31T08:00:00Z",
        "tags": "tokyo,prod", "group_name": "asia"
      }
    ]
  }
}
```

### 示例：Prometheus 抓取

```yaml
scrape_configs:
  - job_name: yumi
    metrics_path: /api/public/prometheus
    params:
      token: ['ym_xxx']
    static_configs:
      - targets: ['api.pawn.eu.org']
    scheme: https
```

或将 token 放 header（推荐）：

```yaml
authorization:
  type: Bearer
  credentials: ym_xxx
```

### 示例：一次性公开探测

```bash
curl "https://api.pawn.eu.org/api/public/ping?host=example.com&port=443&token=ym_xxx"
```

```json
{ "success": true, "latency": 12.3, "host": "example.com", "port": 443 }
```

## 管理接口（JWT）

所有管理接口都要求登录态 JWT。完整路由清单见 [api/routes.go](../backend/server/api/routes.go)；下面按域分类列出。

### 节点 Agent

```
GET    /api/agents                       # 含最新指标
GET    /api/agents/groups
GET    /api/agents/:id
PATCH  /api/agents/:id                   # name / tags / group_name / notes / country / region
DELETE /api/agents/:id
GET    /api/agents/:id/metrics/latest
GET    /api/agents/:id/metrics/history   # ?limit=1..1000
```

### Token

```
POST   /api/tokens                       # 见 01-getting-started
GET    /api/tokens
GET    /api/tokens/capabilities
DELETE /api/tokens/:id
```

### 用户与 OAuth Admin

```
GET    /api/users
POST   /api/users
DELETE /api/users/:id

GET    /api/oauth-admins
POST   /api/oauth-admins
DELETE /api/oauth-admins/:id
```

OAuth 登录默认拒绝陌生账户，必须先在 `oauth-admins` 白名单中加入对应 GitHub / Google 标识。OAuth 起点：

```
GET /api/auth/oauth/github           # 重定向到 GitHub 授权
GET /api/auth/oauth/github/callback  # 回调，签发 JWT
GET /api/auth/oauth/google
GET /api/auth/oauth/google/callback
```

### 站点设置

```
GET /api/site-settings
PUT /api/site-settings                  # body: { "key": "value", ... }
```

Worker 沙盒限制也存在 site_settings：`worker_timeout_ms`、`worker_max_fetches`、`worker_fetch_timeout_ms`、`worker_max_body_bytes`、`worker_allowed_hosts`。

### Webhook 订阅

见 [05-webhooks.md](./05-webhooks.md)。

```
GET    /api/webhooks
POST   /api/webhooks                     # 创建时返回 secret 明文（仅一次）
PATCH  /api/webhooks/:id
DELETE /api/webhooks/:id
GET    /api/webhooks/:id/deliveries      # ?limit=1..500
POST   /api/webhooks/:id/test
```

### Worker 任务与触发器

见 [06-workers.md](./06-workers.md)。

```
# Cron 任务
GET    /api/worker/jobs
POST   /api/worker/jobs
GET    /api/worker/jobs/:id
PATCH  /api/worker/jobs/:id
DELETE /api/worker/jobs/:id
POST   /api/worker/jobs/:id/pause
POST   /api/worker/jobs/:id/resume
POST   /api/worker/jobs/:id/run          # 立即手动执行
GET    /api/worker/jobs/:id/runs         # ?limit=1..500
GET    /api/worker/schedule/preview?expr=<cron>   # 预览未来 5 次触发时间

# HTTP Trigger
GET    /api/worker/triggers
POST   /api/worker/triggers              # 字段 sign=true 时返回明文 secret
PATCH  /api/worker/triggers/:id
DELETE /api/worker/triggers/:id
POST   /api/worker/triggers/:id/secret   # body: {"sign": true|false} 轮换或清除签名
GET    /api/worker/triggers/:id/calls    # ?limit=1..500
```

### Ping 监控

```
GET    /api/ping/targets
POST   /api/ping/targets                 # type: tcp | icmp
PATCH  /api/ping/targets/:id
DELETE /api/ping/targets/:id
GET    /api/ping/targets/:id/results     # ?limit=1..500
POST   /api/ping/targets/:id/check       # 立即触发一次
GET    /api/ping/targets/:id/chart       # ?minutes=1..1440 ?limit=1..1000

POST   /api/ping/targets/:id/sources
DELETE /api/ping/sources/:sid
```

任何 ping 目标的增删改都会通过 `Hub.BroadcastPingTargets` 实时推送给所有在线 Agent，无需重启。

### Telegram Bot 集成

```
GET    /api/telegram/bots
POST   /api/telegram/bots
PATCH  /api/telegram/bots/:id
DELETE /api/telegram/bots/:id
POST   /api/telegram/bots/:id/test       # 发送测试消息
POST   /api/telegram/bots/:id/setup      # 一键设置 webhook + commands
POST   /api/telegram/bots/:id/webhook    # 仅设置 Telegram webhook URL
GET    /api/telegram/bots/:id/commands
POST   /api/telegram/bots/:id/commands
POST   /api/telegram/bots/:id/commands/sync
PATCH  /api/telegram/bots/:id/commands/:command_id
DELETE /api/telegram/bots/:id/commands/:command_id

GET    /api/telegram/monitor             # bot 友好的节点概览（含告警）
GET    /api/telegram/alerts              # 当前告警列表

POST   /api/telegram/webhook/:id         # ← Telegram 服务器回调，公开
```

### 主题

见 [07-themes.md](./07-themes.md)。

```
GET    /api/themes
POST   /api/themes/install               # 上传 zip 包
POST   /api/themes/activate              # body: {"id": "xxx"}
DELETE /api/themes
GET    /api/themes/:id/options
POST   /api/themes/:id/options           # 保存选项值
```

### 系统统计

```
GET /api/stats        # 节点数、用户数、token 数、ping 目标数、运行时间等
```

## 字段规范

- 时间统一使用 RFC 3339（UTC），如 `2026-05-31T08:00:00Z`
- 字节计数（`memory_*`、`disk_*`、`network_*`）单位为 byte
- 百分比（`*_percent`）值域 `[0, 100]`
- 节点 status 取值：`online` / `offline`
- Ping target type：`tcp` / `icmp`；status：`up` / `down` / `unknown`
