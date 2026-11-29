#!/bin/bash
# Expose only the credential-free, read-only aggregate Command Center.
set -euo pipefail
test "$(id -u)" = 0
curl --max-time 5 -fsS http://127.0.0.1:8090/healthz >/dev/null
test "$(curl --max-time 5 -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:8090/)" = 405
install -d -m 0755 /usr/share/keyrings
curl --proto '=https' -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg -o /usr/share/keyrings/cloudflare-main.gpg
chmod 644 /usr/share/keyrings/cloudflare-main.gpg
printf '%s\n' 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared noble main' > /etc/apt/sources.list.d/cloudflared.list
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y cloudflared
cloudflared --version
# Transient, not enabled at boot. Bound exposure to 30 minutes; the host
# shutdown safeguard or daily EC2 stop may end it sooner.
if systemctl is-active --quiet aether-public-view.service; then
  echo 'An existing public-view tunnel is active; refuse duplicate.'
  exit 1
fi
systemd-run --unit=aether-public-view --property=DynamicUser=yes --property=NoNewPrivileges=yes --property=ProtectSystem=strict --property=ProtectHome=yes --property=PrivateTmp=yes --property=RuntimeMaxSec=1800 --setenv=HOME=/tmp /usr/bin/cloudflared tunnel --protocol http2 --no-autoupdate --metrics 127.0.0.1:20241 --url http://127.0.0.1:8090
for i in $(seq 1 40); do
  url=$(journalctl -u aether-public-view.service --since '-2 minutes' --no-pager -o cat | grep -Eo 'https://[a-z0-9-]+\.trycloudflare\.com' | tail -n 1 || true)
  if [[ "$url" =~ ^https://[a-z0-9-]+\.trycloudflare\.com$ ]]; then
    if curl --max-time 8 -fsS "$url/api/v1/status" | jq -e '(.Services|length)==8 and (.Metrics|length)==6' >/dev/null; then
      test "$(curl --max-time 8 -s -o /dev/null -w '%{http_code}' -X POST "$url/")" = 405
      test "$(curl --max-time 8 -s -o /dev/null -w '%{http_code}' "$url/api/v1/incidents")" = 404
      echo "VERIFIED_PUBLIC_URL=$url"
      exit 0
    fi
  fi
  sleep 2
done
journalctl -u aether-public-view.service --no-pager -n 30
systemctl stop aether-public-view.service || true
exit 1
