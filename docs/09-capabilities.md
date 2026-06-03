# Capability 参考

API token 的细粒度授权基于 capability 字符串。本文档列出所有定义在 [auth/capabilities.go](../backend/server/auth/capabilities.go) 的 capability 与匹配规则。

## 匹配规则

`Token.HasCapability(cap)` 的判定（见 [model/models.go](../backend/server/model/models.go)）：

1. **空 capability** —— 永远命中
2. **`admin`** —— 通配，匹配任何 capability
3. **精确匹配** —— `nodes:read` 命中 `nodes:read`
4. **命名空间通配** —— `nodes:*` 命中所有 `nodes:<verb>`
5. **legacy 兜底** —— token 没有显式 capabilities 时按 type 推断：
   - `full` → `["admin", "agent:connect"]`
   - `restricted` → `["public:read", "kv:read"]`

## Capability 全集

| Capability | 描述 | 典型用途 |
|-----------|------|---------|
| `admin` | 完全管理权限（隐含其他全部） | 管理类自动化脚本 |
| `agent:connect` | 通过 `/ws/agent` 接入 | Yumi Agent token |
| `nodes:read` | 读节点与清单 | 公开聚合页 |
| `nodes:write` | 修改节点元数据（name/tags/group/notes） | 自动化打标签 |
| `metrics:read` | 读指标历史 | 监控系统拉数据 |
| `ping:read` | 读 ping 目标、源、图表 | 状态页 |
| `ping:write` | 增删改 ping 目标与源 | CI / IaC |
| `tokens:read` | 列出 API token | 审计 |
| `tokens:write` | 创建 / 撤销 token | 自动化签发 |
| `users:read` | 列出用户 | 审计 |
| `users:write` | 创建 / 删除用户 | 用户运维 |
| `theme:read` | 读主题 manifest 与选项 | 主题市场 |
| `theme:write` | 安装、激活、配置主题 | 部署流水线 |
| `settings:read` | 读站点设置 | 监控 |
| `settings:write` | 改站点设置 | 自动化运维 |
| `telegram:read` | 读 Telegram bot 配置与告警 | bot 自查 |
| `telegram:write` | 管理 Telegram bot、命令、webhook | bot 部署 |
| `kv:read` | 读 KV 存储（按 token 自动加 namespace） | Worker 脚本 |
| `kv:write` | 写 KV 存储 | Worker 脚本 |
| `worker:run` | 通过 JSON-RPC 执行 JS 脚本 | 自动化 |
| `webhook:write` | 注册出站 webhook 订阅 | 集成自动化 |
| `public:read` | 访问 `/api/public/*` | 状态页、第三方主题 |

## 推荐组合

### 浏览器公开页

```json
{ "type": "restricted", "capabilities": ["public:read"] }
```

### Yumi Agent

```json
{ "type": "full", "capabilities": ["agent:connect"] }
```

### 监控系统抓 Prometheus

```json
{ "type": "restricted", "capabilities": ["public:read"] }
```

### Worker 脚本 token（通用）

```json
{ "type": "restricted", "capabilities": ["kv:read", "kv:write", "worker:run", "public:read"] }
```

### 状态页 + 实时 WS

```json
{ "type": "restricted", "capabilities": ["public:read"] }
```

`/ws/public` 当前不强制 capability（任意有效 token 即可），但生产环境建议显式 `public:read`。

### CI/CD 管理

```json
{ "type": "full", "capabilities": ["nodes:write", "ping:write", "settings:write"] }
```

### 完全管理权限

```json
{ "type": "full", "capabilities": ["admin"] }
```

## 调用方如何判断自己有哪些权限

```bash
curl -H "Authorization: Bearer ym_xxx" \
  https://api.pawn.eu.org/api/v1/rpc/methods
```

返回的 `methods[].available` 字段表示当前 token 是否能调用该 JSON-RPC 方法，可作为 capability 自检。

REST 端点没有内省接口；统一约定 401 = token 无效，403 = 缺 capability，错误响应中会带：

```json
{
  "error": "insufficient capability",
  "required_capability": "ping:write"
}
```

## 命名空间通配示例

如果 token 有 `ping:*`，则下列方法都能用：

- `yumi.ping.list`（需要 `ping:read` 或 `public:read`）
- `yumi.ping.results`（同上）
- 任何后续新增的 `ping:<verb>` capability

类似地 `kv:*` 同时给 `kv:read` 和 `kv:write`。
