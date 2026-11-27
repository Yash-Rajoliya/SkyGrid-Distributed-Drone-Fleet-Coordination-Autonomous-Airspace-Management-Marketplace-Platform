
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

command -v docker >/dev/null 2>&1 || {
  echo "[dev][error] Docker is required." >&2
  exit 1
}

docker compose version >/dev/null 2>&1 || {
  echo "[dev][error] Docker Compose plugin is required." >&2
  exit 1
}

[[ -f docker-compose.yml ]] || {
  echo "[dev][error] docker-compose.yml not found at repository root." >&2
  exit 1
}

ACTION="${1:-up}"

case "$ACTION" in
  up)
    docker compose up --build
    ;;
  detached)
    docker compose up --build -d
    docker compose ps
    ;;
  down)
    docker compose down
    ;;
  logs)
    docker compose logs -f --tail=200
    ;;
  status)
    docker compose ps
    ;;
  *)
    echo "Usage: $0 {up|detached|down|logs|status}" >&2
    exit 2
    ;;
esac
