
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

SEED_DIR="${SEED_DIR:-db/seeds}"
DATABASE_URL="${DATABASE_URL:-}"
SEED_COMMAND="${SEED_COMMAND:-}"

[[ "${CONFIRM_SEED:-0}" == "1" ]] || {
  echo "[seed][error] Set CONFIRM_SEED=1 to run database seeding." >&2
  exit 1
}

[[ -n "$DATABASE_URL" ]] || {
  echo "[seed][error] DATABASE_URL must be set." >&2
  exit 1
}

if [[ "${APP_ENV:-development}" == "production" &&
      "${ALLOW_PRODUCTION_SEED:-0}" != "1" ]]; then
  echo "[seed][error] Production seeding is disabled." >&2
  exit 1
fi

[[ -d "$SEED_DIR" ]] || {
  echo "[seed][error] Seed directory not found: $SEED_DIR" >&2
  exit 1
}

[[ -n "$SEED_COMMAND" ]] || {
  echo "[seed][error] Set SEED_COMMAND to a project-specific seeder." >&2
  exit 1
}

command -v "$SEED_COMMAND" >/dev/null 2>&1 || {
  echo "[seed][error] Seeder executable not found: $SEED_COMMAND" >&2
  exit 1
}

"$SEED_COMMAND" "$SEED_DIR" "$DATABASE_URL"
echo "[seed] Seeding command completed."
