#!/usr/bin/env bash
# Menjalankan Arashi di lokal.
#
#   ./run.sh hare   backend (port 8080); menyalakan database dulu
#   ./run.sh kion   frontend (port 5173)
#   ./run.sh riwayat  ambil riwayat NASA 3 tahun, sekali saja
#   ./run.sh db     hanya menyalakan database
#
# Buka dua terminal: satu untuk hare, satu untuk kion.
# Ctrl+C menghentikan proses di terminal itu. Database tetap hidup.

set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

# DSN bisa diganti dari luar: ARASHI_DSN=... ./run.sh hare
dsn_default='postgres://postgres:arashi@127.0.0.1:5432/arashi?sslmode=disable'

db() {
	docker start arashi-pg >/dev/null
	echo "database arashi-pg hidup"
}

hare() {
	db
	cd "$root/hare"
	export ARASHI_DSN="${ARASHI_DSN:-$dsn_default}"
	exec go run ./cmd/hare -listen 127.0.0.1:8080 -every 6h
}

riwayat() {
	db
	cd "$root/hare"
	export ARASHI_DSN="${ARASHI_DSN:-$dsn_default}"
	exec go run ./cmd/hare -nasa-history 3
}

kion() {
	cd "$root/kion"
	exec docker run --rm -it --user="$(id -u)" -e HOME=/tmp \
		-e npm_config_cache=/tmp/.npm \
		-p 127.0.0.1:5173:5173 \
		-v "$PWD:/data" -w /data bfitech/nodetester:24 \
		bash -c 'npm i && npm run dev -- --host 0.0.0.0'
}

case "${1:-}" in
	hare) hare ;;
	kion) kion ;;
	db) db ;;
	riwayat) riwayat ;;
	*)
		echo "pakai: $0 {hare|kion|db|riwayat}" >&2
		exit 2
		;;
esac
