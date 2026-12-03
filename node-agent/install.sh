#!/usr/bin/env bash
set -Eeuo pipefail

# Install AMIN Node Agent on an Xray node host. Run as root from the extracted
# offline release bundle; the panel itself does not need this service.
[[ ${EUID} -eq 0 ]] || { echo "Run as root: sudo ./install.sh" >&2; exit 1; }

HERE="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

SOURCE="${HERE}/amin-node-agent-linux-${ARCH}"
[[ -x "$SOURCE" ]] || { echo "Missing Agent binary: $SOURCE" >&2; exit 1; }

if [[ -z "${AMIN_XRAY_CONFIG:-}" ]]; then
  for candidate in /usr/local/etc/xray/config.json /etc/xray/config.json; do
    if [[ -s "$candidate" ]]; then AMIN_XRAY_CONFIG="$candidate"; break; fi
  done
fi
: "${AMIN_XRAY_CONFIG:?Set AMIN_XRAY_CONFIG to the active Xray JSON config path}"
[[ -f "$AMIN_XRAY_CONFIG" ]] || { echo "Xray config not found: $AMIN_XRAY_CONFIG" >&2; exit 1; }

if [[ -z "${AMIN_XRAY_BINARY:-}" ]]; then
  AMIN_XRAY_BINARY="$(command -v xray || true)"
fi
: "${AMIN_XRAY_BINARY:?Set AMIN_XRAY_BINARY to the Xray executable}"
[[ -x "$AMIN_XRAY_BINARY" ]] || { echo "Xray binary is not executable: $AMIN_XRAY_BINARY" >&2; exit 1; }

AMIN_XRAY_SERVICE="${AMIN_XRAY_SERVICE:-xray}"
AMIN_NODE_LISTEN="${AMIN_NODE_LISTEN:-127.0.0.1:8787}"
AMIN_NODE_TOKEN="${AMIN_NODE_TOKEN:-$(openssl rand -hex 32)}"
[[ ${#AMIN_NODE_TOKEN} -ge 32 ]] || { echo "AMIN_NODE_TOKEN must be at least 32 characters" >&2; exit 1; }

install -d -m 0755 /usr/local/bin /etc/amin-node-agent
install -m 0755 "$SOURCE" /usr/local/bin/amin-node-agent
umask 077
cat > /etc/amin-node-agent/agent.env <<EOF
AMIN_NODE_TOKEN=$AMIN_NODE_TOKEN
AMIN_NODE_LISTEN=$AMIN_NODE_LISTEN
AMIN_XRAY_CONFIG=$AMIN_XRAY_CONFIG
AMIN_XRAY_BINARY=$AMIN_XRAY_BINARY
AMIN_XRAY_SERVICE=$AMIN_XRAY_SERVICE
EOF
chmod 0600 /etc/amin-node-agent/agent.env

cat > /etc/systemd/system/amin-node-agent.service <<'UNIT'
[Unit]
Description=AMIN Node Agent
After=network.target

[Service]
Type=simple
User=root
EnvironmentFile=/etc/amin-node-agent/agent.env
ExecStart=/usr/local/bin/amin-node-agent
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true
ProtectHome=true
ProtectSystem=full
ReadWritePaths=/etc/amin-node-agent

[Install]
WantedBy=multi-user.target
UNIT

# The Agent atomically replaces the Xray config and asks systemd to restart Xray.
# Keep the configured Xray config directory writable inside this unit's sandbox.
sed -i "s#^ReadWritePaths=.*#ReadWritePaths=/etc/amin-node-agent $(dirname "$AMIN_XRAY_CONFIG")#" /etc/systemd/system/amin-node-agent.service

systemctl daemon-reload
systemctl enable --now amin-node-agent.service
systemctl is-active --quiet amin-node-agent.service

echo
echo "AMIN Node Agent installed and running."
echo "Health check (local only): curl http://127.0.0.1:8787/health"
echo "Keep port 8787 private. Use a private network or SSH tunnel from the panel."
echo "Copy this token into the AMIN-UI node configuration:"
echo "$AMIN_NODE_TOKEN"
