# Worker 与 SDK

Worker 是 Yumi 内置的 JS 脚本沙盒，基于 [goja](https://github.com/dop251/goja) 实现。提供三种入口：

| 入口 | 触发方式 | request 全局 | 拥有者 token |
|------|---------|-------------|------------|
| **JSON-RPC** `yumi.worker.run` | 主动调用 | 不存在 | 调用 token |
| **Cron Job** | 定时调度 | 不存在 | Job 创建时绑定的 token |
| **HTTP Trigger** `/api/triggers/:slug` | 公开 URL | 存在 | Trigger 创建时绑定的 token |

脚本必须返回 **JSON 可序列化值**（对象 / 数组 / 字符串 / 数字 / 布尔 / null），返回值即响应体。

## 沙盒限制

默认值（可在 `site_settings` 修改，键名见下表）：

| Setting Key | 默认 | 含义 |
|-------------|-----|------|
| `worker_timeout_ms` | 5000 | 脚本墙钟时间上限 |
| `worker_max_fetches` | 8 | 单次执行最多 fetch 次数 |
| `worker_fetch_timeout_ms` | 4000 | 每次 fetch 超时 |
| `worker_max_body_bytes` | 262144 | 每次 fetch 响应体上限（字节） |
| `worker_allowed_hosts` | （空 = 全部禁止） | 逗号分隔；支持 `*.example.com` 后缀 |

console 输出最多缓冲 64 KB，超出部分静默丢弃。

## TypeScript 类型

`GET /api/worker/yumi.d.ts` 返回完整声明文件，IDE 中：

```typescript
/// <reference path="./yumi.d.ts" />
```

即可获得 `yumi.*`、`request`、`console` 全局补全。原始定义见 [api/worker_sdk_typings.go](../backend/server/api/worker_sdk_typings.go)。

## 全局对象

### `yumi`

```typescript
yumi.kvGet(key: string): string;            // 不存在返回 ""
yumi.kvSet(key: string, value: string): void;
yumi.kvDelete(key: string): void;
yumi.kvList(prefix: string, limit?: number): string[];   // 默认 100
yumi.now(): number;                          // 服务端 Unix 毫秒
yumi.token: { id: number; name: string; type: string } | undefined;
yumi.fetch(url: string, init?: FetchInit): FetchResult;
```

**KV 自动按拥有者 token 命名空间隔离**：脚本中写的 `"foo"` 实际存储为 `tenant:<token_id>:foo`，不同 token 互不可见。`kvList` 返回值会去掉 tenant 前缀，调用方看到的就是自己写过的 key。

### `request`（仅 HTTP Trigger）

```typescript
request: {
  method: string;
  path: string;
  query: Record<string, string>;
  headers: Record<string, string>;   // Authorization / Cookie / X-Yumi-Signature 已被剥离
  body: string;                      // 原始 utf-8，最长 256 KB
  json: any | null;                  // Content-Type 为 application/json 时预解析
  remote_ip: string;
  received_at: number;               // Unix 毫秒
};
```

### `console`

`log` / `info` / `warn` / `error` / `debug` 全部写入同一缓冲，每行带 `[level]` 前缀。

### `fetch`

**同步阻塞调用**（不需要 await），返回：

```typescript
type FetchResult = {
  ok: boolean;
  status?: number;
  headers?: Record<string, string>;
  body?: string;
  error?: string;     // ok=false 时填充
};
```

只允许 `http://` / `https://`，host 必须命中 `worker_allowed_hosts`。`init.body` 只支持字符串，发 JSON 请自行 `JSON.stringify`。

## Cron Job

### 调度表达式

源自 [scheduler/cron.go](../backend/server/scheduler/cron.go)：

- `@every <duration>` —— 例如 `@every 30s`、`@every 5m`、`@every 2h`，最小 30 秒
- 5 字段标准 cron —— `minute hour dom month dow`，支持 `*` `*/N` `a-b` `a,b,c`，使用服务器本地时区

### 创建

```bash
curl -X POST https://api.pawn.eu.org/api/worker/jobs \
  -H "Authorization: Bearer $JWT" -H "Content-Type: application/json" \
  -d '{
    "name": "ping-self",
    "schedule": "@every 5m",
    "token_id": 12,
    "timeout": 10,
    "enabled": true,
    "script": "const r = yumi.fetch(\"https://example.com/health\"); yumi.kvSet(\"last_health\", String(yumi.now())); return { ok: r.ok };"
  }'
```

`token_id` 是脚本运行时的所属 token；KV 操作落到该 token 的 namespace。**未绑定 token 的 cron job 走全局 KV namespace（不推荐用于第三方场景）**。

### 预览

```bash
curl -H "Authorization: Bearer $JWT" \
  "https://api.pawn.eu.org/api/worker/schedule/preview?expr=@every%201h"
```

```json
{ "expr": "@every 1h", "next": ["2026-05-31T09:00:00Z", ...5 项] }
```

### 手动触发与查询

```bash
POST /api/worker/jobs/:id/run        # 立即执行
POST /api/worker/jobs/:id/pause      # 关闭调度
POST /api/worker/jobs/:id/resume
GET  /api/worker/jobs/:id/runs       # 历史执行（默认 100）
```

每条 run 记录包含 `started_at` `duration_ms` `status` (`ok` / `error` / `timeout`) `error` `result_json` `logs`。运行历史保留 7 天。

## HTTP Trigger

公开 URL：`/api/triggers/<slug>`。Slug 由 `[a-z0-9-_]` 组成，最长 64 字符。

### 创建

```bash
curl -X POST https://api.pawn.eu.org/api/worker/triggers \
  -H "Authorization: Bearer $JWT" -H "Content-Type: application/json" \
  -d '{
    "slug": "github-webhook",
    "name": "GitHub push handler",
    "token_id": 12,
    "methods": "POST",
    "sign": true,
    "timeout": 8,
    "script": "if (request.method !== \"POST\") return { ok: false }; yumi.kvSet(\"gh_last\", request.body); return { ok: true };"
  }'
```

`sign: true` 时响应中包含 `secret: "trig_<hex>"`，**只此一次**。`methods` 默认 `POST`，可填 `"GET,POST"` 等。

### 调用

```bash
curl -X POST https://api.pawn.eu.org/api/triggers/github-webhook \
  -H "Content-Type: application/json" \
  -H "X-Yumi-Signature: sha256=<hmac>" \
  -d '{"ref":"refs/heads/main"}'
```

签名规则与 Webhook 相同：`HMAC-SHA256(secret, raw_body)` 取 hex，前缀 `sha256=`。Trigger 不签时只校验 slug 是否存在、是否启用、HTTP method 是否允许。

响应：

- 脚本返回非 `null` → 整个值作为响应体
- 脚本返回 `null` 或不返回 → 自动返回 `{"ok":true}`
- 脚本抛错 → `500 {"error": "<message>"}`

### 限速

匿名调用走 IP 桶 120 req/min（突发 30）。

### 调用历史

```bash
GET /api/worker/triggers/:id/calls?limit=100
```

每条记录含 `method` `status_code` `remote_ip` `status` (`ok`/`error`/`timeout`/`denied`) `duration_ms` `logs`。保留 7 天。

### Secret 轮换

```bash
POST /api/worker/triggers/:id/secret
{ "sign": true }    # 生成新 secret
{ "sign": false }   # 关闭签名校验
```

## 完整脚本示例

### 1. 简单 KV 计数器

```javascript
const key = `counter:${request.query.name || 'default'}`;
const cur = parseInt(yumi.kvGet(key) || '0', 10);
yumi.kvSet(key, String(cur + 1));
return { name: request.query.name, count: cur + 1 };
```

### 2. 调用上游 API + 缓存

```javascript
const cached = yumi.kvGet('weather:tokyo');
const cachedTs = parseInt(yumi.kvGet('weather:tokyo:ts') || '0', 10);
if (cached && yumi.now() - cachedTs < 300_000) {
  return { source: 'cache', data: JSON.parse(cached) };
}

const r = yumi.fetch('https://api.example.com/weather/tokyo');
if (!r.ok) {
  console.error('upstream failed:', r.error);
  return { source: 'error', error: r.error };
}
yumi.kvSet('weather:tokyo', r.body);
yumi.kvSet('weather:tokyo:ts', String(yumi.now()));
return { source: 'fresh', data: JSON.parse(r.body) };
```

### 3. Cron 巡检

```javascript
// schedule: @every 5m
const r = yumi.fetch('https://example.com/healthz');
const log = `${new Date(yumi.now()).toISOString()} ${r.ok ? 'OK' : 'FAIL ' + r.error}`;
const history = (yumi.kvGet('healthz:log') || '').split('\n').slice(-99);
history.push(log);
yumi.kvSet('healthz:log', history.join('\n'));
return { ok: r.ok };
```

## 限制总览

- 不支持 `setTimeout` / `Promise` 异步（goja 同步执行模型）
- 不支持模块导入，所有代码必须是顶层一段
- 顶层 `return` 也允许，会自动包装为 IIFE
- 无文件系统、无环境变量、无原生 fetch（只能用 `yumi.fetch`）
- 无法访问其他 token 的 KV
