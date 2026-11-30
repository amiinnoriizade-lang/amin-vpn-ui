#!/usr/bin/env bash
set -Eeuo pipefail
[[ $EUID -eq 0 ]] || { echo "Run as root: bash install.sh"; exit 1; }
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN="$ROOT/amin-panel-amd64"
[[ -s "$BIN" ]] || { echo "Missing native binary: $BIN"; exit 1; }
install -d -m 0750 /opt/amin-panel /var/lib/amin-panel/{db,bin,logs} /var/log/amin-panel
install -m 0755 "$BIN" /usr/local/bin/amin-panel
if [[ ! -f /etc/amin-panel.env ]]; then
  PASS="$(openssl rand -base64 24 | tr -d '/+=' | cut -c1-24)"
  SECRET="$(openssl rand -hex 48)"
  cat >/etc/amin-panel.env <<EOF
VPNUI_DB_FOLDER=/var/lib/amin-panel/db
VPNUI_BIN_FOLDER=/var/lib/amin-panel/bin
VPNUI_LOG_FOLDER=/var/log/amin-panel
VPNUI_LOG_LEVEL=info
EOF
  chmod 0600 /etc/amin-panel.env
  set -a; source /etc/amin-panel.env; set +a
  /usr/local/bin/amin-panel setting -port 8090 -username admin -password "$PASS" -webBasePath aminpanel
  printf '%s\n' "Initial AMIN PANEL login: admin" "Initial AMIN PANEL password: $PASS" "URL: http://SERVER-IP:8090/aminpanel/" | tee /root/AMIN-PANEL-CREDENTIALS.txt
  chmod 0600 /root/AMIN-PANEL-CREDENTIALS.txt
fi
cat >/etc/systemd/system/amin-panel.service <<'EOF'
[Unit]
Description=AMIN PANEL native VPN management
After=network-online.target
Wants=network-online.target
[Service]
Type=simple
User=root
EnvironmentFile=/etc/amin-panel.env
WorkingDirectory=/opt/amin-panel
ExecStart=/usr/local/bin/amin-panel run
Restart=on-failure
RestartSec=5
LimitNOFILE=1048576
[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable --now amin-panel
sleep 2
systemctl --no-pager --full status amin-panel || true
echo
echo "AMIN PANEL installed. Credentials: /root/AMIN-PANEL-CREDENTIALS.txt"
echo "Restrict TCP/8090 to trusted IPs and configure HTTPS before public exposure."
