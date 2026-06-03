# Yumi Project

Server monitoring system: Go backend (Gin + SQLite + WebSocket) + React dashboard + vanilla JS public page.

## Paths
- Backend: `backend/server/` — Go 1.19+, build with `go build -o /opt/yumi/yumi-server .`
- Dashboard: `frontend/dashboard/` — React + TypeScript + Vite
- Public page: `frontend/public-page/` — vanilla HTML/CSS/JS

## Deploy
- Server: root@155.248.195.94 (SSH key ~/.ssh/id_rsa)
- Backend: `/opt/yumi/yumi-server` (restart: `pkill yumi-server; nohup /opt/yumi/yumi-server > /var/log/yumi-server.log 2>&1 &`)
- Dashboard: `/opt/yumi/frontend/dashboard/`
- Public page: `/opt/yumi/frontend/public-page/`
- Agent: `/opt/yumi/deploy/start-agent.sh`
- Nginx per-domain routing: dash/web/api.pawn.eu.org → 172.18.0.1 (Docker bridge)

## Key config
- DB: SQLite WAL mode, `_foreign_keys=on`, `_busy_timeout=5000`
- MaxOpenConns: 10, MaxIdleConns: 5
- JWT secret via `YUMI_JWT_SECRET` env
- Restricted token: `ym_7d25786ae0bf0d8b10d0ea112daa5517651a0aa784c79695acd1b75444a9e4b3`
- NPM admin: admin/admin123
