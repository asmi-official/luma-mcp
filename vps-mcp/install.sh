#!/usr/bin/env bash
# Memasang atau memperbarui vps-mcp di VPS. Dijalankan sebagai root dari folder berisi binary `vps-mcp` dan file lain
# di folder ini (workflow "VPS MCP" yang menyalinnya):
#   ./install.sh https://vps-mcp.domainmu.com
# Kata sandi login: baris pertama file `password` di folder ini kalau ada (dari secret VPS_MCP_PASSWORD di GitHub).
# Kalau tidak ada, yang lama dipakai terus, atau dibuat acak pada pemasangan pertama.
# Aman dijalankan ulang: sesi dan containers.json yang sudah ada tidak diubah. Kata sandi tidak pernah
# dicetak, karena log GitHub Actions repo publik bisa dibaca siapa saja.
set -Eeuo pipefail

PUBLIC_URL=${1:-}
if ! [[ "$PUBLIC_URL" =~ ^https://[a-z0-9.-]+$ ]]; then echo "Pakai: $0 https://<domain> (tanpa garis miring di akhir)"; exit 1; fi
[ "$(id -u)" = 0 ] || { echo "Jalankan sebagai root"; exit 1; }
command -v systemctl >/dev/null || { echo "VPS ini tidak memakai systemd"; exit 1; }
docker info >/dev/null || { echo "Docker tidak berjalan"; exit 1; }
docker compose version >/dev/null || { echo "docker compose tidak ada"; exit 1; }
cd "$(dirname "$0")"

CONF=/etc/vps-mcp
APP=/opt/vps-mcp
install -d -m 700 "$CONF"
install -d -m 755 "$APP" "$APP/data" /var/lib/vps-mcp /var/lib/vps-mcp/run

random() { od -An -tx1 -N "$1" /dev/urandom | tr -d ' \n'; }
if [ ! -f "$CONF/env" ]; then
  (umask 077; printf 'VPS_MCP_PASSWORD=%s\nVPS_MCP_SECRET=%s\n' "$(random 16)" "$(random 32)" > "$CONF/env")
fi
if [ -s password ]; then
  given=$(head -n 1 password | tr -d '\r')
  rm -f password
  [[ "$given" =~ ^[A-Za-z0-9_-]{24,128}$ ]] \
    || { echo "::error::VPS_MCP_PASSWORD harus 24 sampai 128 karakter: huruf, angka, - atau _"; exit 1; }
  sed -i '/^VPS_MCP_PASSWORD=/d' "$CONF/env"
  printf 'VPS_MCP_PASSWORD=%s\n' "$given" >> "$CONF/env"
  echo "Kata sandi login memakai secret VPS_MCP_PASSWORD"
fi
sed -i '/^VPS_MCP_PUBLIC_URL=/d' "$CONF/env"
echo "VPS_MCP_PUBLIC_URL=$PUBLIC_URL" >> "$CONF/env"

# Izin awal: hanya container aplikasi Luma dan Middleware AI yang sedang ada. Database dan proxy tidak termasuk.
if [ ! -f "$CONF/containers.json" ]; then
  docker ps -a --format '{{.Names}}' \
    | grep -E '^(luma(-prod)?-(backend|frontend)|luma-mcp|middleware-skill-ai(-fe)?(-dev)?)$' | sort \
    | awk 'BEGIN { printf "{" } { printf "%s\n  \"%s\": [\"logs\", \"restart\", \"rollback\"]", (NR > 1 ? "," : ""), $0 } END { print "\n}" }' \
    > "$CONF/containers.json" || true
fi
echo "Container yang diizinkan ($CONF/containers.json):"
cat "$CONF/containers.json"

install -m 755 vps-mcp /usr/local/bin/vps-mcp.new
mv -f /usr/local/bin/vps-mcp.new /usr/local/bin/vps-mcp
install -m 644 vps-mcp-agent.service /etc/systemd/system/vps-mcp-agent.service
systemctl daemon-reload
systemctl enable --quiet vps-mcp-agent
systemctl restart vps-mcp-agent

install -m 755 vps-mcp "$APP/vps-mcp"
install -m 644 Dockerfile docker-compose.yml "$APP/"
docker network inspect proxy-net >/dev/null 2>&1 || docker network create proxy-net >/dev/null
cd "$APP"
docker compose up -d --build --force-recreate --quiet-pull
docker image prune -f >/dev/null || true

for _ in $(seq 1 20); do
  if curl -fsS "http://127.0.0.1:${VPS_MCP_PORT:-8091}/health" >/dev/null 2>&1 && systemctl is-active --quiet vps-mcp-agent; then
    echo "vps-mcp $(/usr/local/bin/vps-mcp version) berjalan."
    echo "Kata sandi login: isi secret VPS_MCP_PASSWORD, atau lihat di VPS dengan sudo grep PASSWORD $CONF/env"
    exit 0
  fi
  sleep 2
done
echo "vps-mcp belum sehat. Periksa di VPS: docker logs vps-mcp; journalctl -u vps-mcp-agent"
exit 1
