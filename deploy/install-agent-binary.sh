#!/bin/bash
# ============================================================
#  Yumi Agent — 二进制一键部署 (systemd 开机自启)
# ============================================================
set -euo pipefail

YUMI_SERVER_URLS="${YUMI_SERVER_URLS:-wss://dash.pawn.eu.org/ws/agent}"
YUMI_TOKEN="${YUMI_TOKEN:-}"
YUMI_AGENT_NAME="${YUMI_AGENT_NAME:-$(hostname)}"
YUMI_INTERVAL="${YUMI_INTERVAL:-5}"

if [ -z "$YUMI_TOKEN" ]; then
  echo "YUMI_TOKEN is required"
  exit 1
fi

is_arm64() { [ "$(uname -m)" = "aarch64" ] || [ "$(uname -m)" = "arm64" ]; }

AGENT_URL="https://dash.pawn.eu.org/agent/yumi-agent-linux-amd64"
if is_arm64; then
  AGENT_URL="https://dash.pawn.eu.org/agent/yumi-agent-linux-arm64"
fi

INSTALL_DIR="/opt/yumi-agent"
BIN="$INSTALL_DIR/yumi-agent"
SERVICE_FILE="/etc/systemd/system/yumi-agent.service"

systemctl stop yumi-agent 2>/dev/null || true
if command -v docker >/dev/null 2>&1; then
  docker rm -f yumi-agent 2>/dev/null || true
fi

if [ -e "$INSTALL_DIR" ] && [ ! -d "$INSTALL_DIR" ]; then
  mv "$INSTALL_DIR" "${INSTALL_DIR}.bak.$(date +%s)"
fi

mkdir -p "$INSTALL_DIR"

echo "=== 下载 Yumi Agent ==="
curl -fsSL "$AGENT_URL" -o "$BIN"
chmod +x "$BIN"
echo "Agent 二进制就绪: $(ls -lh "$BIN")"

if ! command -v ping >/dev/null 2>&1; then
  if command -v apt-get >/dev/null 2>&1; then
    apt-get update && apt-get install -y iputils-ping
  elif command -v yum >/dev/null 2>&1; then
    yum install -y iputils
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y iputils
  elif command -v apk >/dev/null 2>&1; then
    apk add --no-cache iputils
  fi
fi

if command -v setcap >/dev/null 2>&1; then
  setcap cap_net_raw+ep "$BIN" 2>/dev/null || true
fi

cat > "$SERVICE_FILE" <<SYSTEMD
[Unit]
Description=Yumi Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=$BIN
Restart=always
RestartSec=10
Environment="YUMI_SERVER_URLS=$YUMI_SERVER_URLS"
Environment="YUMI_TOKEN=$YUMI_TOKEN"
Environment="YUMI_AGENT_NAME=$YUMI_AGENT_NAME"
Environment="YUMI_INTERVAL=$YUMI_INTERVAL"

[Install]
WantedBy=multi-user.target
SYSTEMD

systemctl daemon-reload
systemctl enable yumi-agent
systemctl restart yumi-agent

echo ""
echo "================================================="
echo "  Yumi Agent (二进制) 部署完成!"
echo "  安装目录: $INSTALL_DIR"
echo "  节点名称: $YUMI_AGENT_NAME"
echo ""
echo "  管理命令:"
echo "  systemctl status yumi-agent"
echo "  journalctl -fu yumi-agent"
echo "  systemctl restart yumi-agent"
echo ""
echo "  卸载命令:"
echo "  systemctl disable --now yumi-agent"
echo "  rm -rf $INSTALL_DIR $SERVICE_FILE"
echo "================================================="
