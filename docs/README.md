# Yumi 第三方开发文档

Yumi 是一个服务器监控平台，对外暴露多种集成方式。本文档描述所有可供第三方调用的接口、协议和扩展点。所有内容根据 [`backend/server/`](../backend/server/) 当前代码生成，与运行时实际行为一致。

## 服务端点

默认监听 `:8080`（`YUMI_SERVER_PORT`），生产部署在 `https://api.pawn.eu.org`。

## 集成总览

| 集成方式 | 协议 | 鉴权 | 用途 |
|---------|------|------|------|
| 公开 REST | HTTP/JSON | restricted token | 状态页、第三方仪表盘、Prometheus 抓取 |
| 管理 REST | HTTP/JSON | JWT | 仪表盘前端、自动化运维 |
| JSON-RPC 2.0 | HTTP | API token | KV、节点查询、JS 沙盒执行 |
| WebSocket（公开） | WSS | restricted token | 浏览器实时状态推送 |
| WebSocket（Agent） | WSS | full / `agent:connect` | Agent 上报指标、分布式 Ping |
| Webhook（出站） | HTTP | HMAC-SHA256 签名 | 推送 agent / ping 状态变更 |
| Worker（Cron） | 内部 | 拥有者 token | 定时执行 JS 脚本 |
| Worker（HTTP Trigger） | HTTP | 可选 HMAC | 公开 URL 同步执行 JS 并返回 |
| Theme | 静态包 | JWT 安装 / restricted 读取 | 自定义公开页 UI 与运行时 |

## 文档目录

1. [快速开始与鉴权](./01-getting-started.md) — Token、JWT、Capability、CORS、限速
2. [REST API](./02-rest-api.md) — `/api/public/*` 公开接口与 `/api/*` 管理接口
3. [JSON-RPC 2.0](./03-jsonrpc.md) — `/api/v1/rpc` 方法目录与错误码
4. [WebSocket](./04-websocket.md) — `/ws/public` 与 `/ws/agent` 协议
5. [Webhook 出站事件](./05-webhooks.md) — 订阅、签名校验、重试策略、事件目录
6. [Worker 与 SDK](./06-workers.md) — Cron 任务、HTTP Trigger、`yumi.*` 全局对象、KV、`fetch` 限制
7. [Theme 主题开发](./07-themes.md) — 主题清单、运行时 SDK、Bootstrap 数据
8. [Agent 接入协议](./08-agent-protocol.md) — Agent 鉴权与 WS 消息格式
9. [Capability 参考](./09-capabilities.md) — 所有 capability 字符串与匹配规则

## 运行时自描述

服务端会持续输出三份机读文档，第三方代码生成器、SDK、对接平台可以直接抓取，无需依赖本仓库：

- `GET /api/public/openapi.json` — 公开 REST 的 OpenAPI 3.0 文档
- `GET /api/public/capabilities` — 整个产品的能力地图（端点 + 分组 + 集成格式）
- `GET /api/v1/rpc/methods` — 当前 token 可调用的 JSON-RPC 方法清单（含 `available` 标记）
- `GET /api/worker/yumi.d.ts` — Worker 运行时的 TypeScript 声明（IDE 补全）

文档与代码不一致时以这四个端点为准。
