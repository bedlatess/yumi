#!/bin/bash
# ============================================================
#  Yumi Agent — Docker 一键部署 (开机自启)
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

systemctl stop yumi-agent 2>/dev/null || true
if command -v docker >/dev/null 2>&1; then
  docker rm -f yumi-agent 2>/dev/null || true
else
  echo "Docker is required for Docker install mode"
  exit 1
fi

if [ -e "$INSTALL_DIR" ] && [ ! -d "$INSTALL_DIR" ]; then
  mv "$INSTALL_DIR" "${INSTALL_DIR}.bak.$(date +%s)"
fi

mkdir -p "$INSTALL_DIR"

echo "=== 下载 Yumi Agent ==="
if ! curl -fsSL "$AGENT_URL" -o "$BIN"; then
  echo "下载失败，尝试 Docker 兜底下载..."
  docker run --rm -v "$INSTALL_DIR:/out" alpine:3.19 sh -c "wget -q '$AGENT_URL' -O /out/yumi-agent"
fi

[ -f "$BIN" ] || { echo "无法获取 agent 二进制"; exit 1; }
chmod +x "$BIN"
echo "Agent 二进制就绪: $(ls -lh "$BIN")"

cat > "$INSTALL_DIR/Dockerfile" <<'DOCKERFILE'
FROM alpine:3.19
RUN apk add --no-cache iputils libcap
COPY yumi-agent /usr/local/bin/yumi-agent
RUN setcap cap_net_raw+ep /usr/local/bin/yumi-agent 2>/dev/null || true
CMD ["yumi-agent"]
DOCKERFILE

docker build -t yumi-agent "$INSTALL_DIR/"

docker run -d \
  --name yumi-agent \
  --restart unless-stopped \
  --network host \
  --pid host \
  --cap-add NET_RAW \
  -e YUMI_SERVER_URLS="$YUMI_SERVER_URLS" \
  -e YUMI_TOKEN="$YUMI_TOKEN" \
  -e YUMI_AGENT_NAME="$YUMI_AGENT_NAME" \
  -e YUMI_INTERVAL="$YUMI_INTERVAL" \
  yumi-agent

echo ""
echo "================================================="
echo "  Yumi Agent (Docker) 部署完成!"
echo "  容器名: yumi-agent"
echo "  节点名称: $YUMI_AGENT_NAME"
echo "  开机自启: unless-stopped"
echo ""
echo "  管理命令:"
echo "  docker logs -f yumi-agent"
echo "  docker restart yumi-agent"
echo "  docker rm -f yumi-agent"
echo "================================================="
