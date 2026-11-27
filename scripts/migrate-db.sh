
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

MIGRATION_DIR="${MIGRATION_DIR:-db/migrations}"
DATABASE_URL="${DATABASE_URL:-}"
MIGRATION_COMMAND="${MIGRATION_COMMAND:-}"

[[ -d "$MIGRATION_DIR" ]] || {
  echo "[migration][error] Migration directory not found: $MIGRATION_DIR" >&2
  exit 1
}

[[ -n "$DATABASE_URL" ]] || {
  echo "[migration][error] DATABASE_URL must be set explicitly." >&2
  exit 1
}

[[ -n "$MIGRATION_COMMAND" ]] || {
  echo "[migration][error] Set MIGRATION_COMMAND to your migration tool executable." >&2
  echo "Example: MIGRATION_COMMAND=migrate $0" >&2
  exit 1
}

command -v "$MIGRATION_COMMAND" >/dev/null 2>&1 || {
  echo "[migration][error] Executable not found: $MIGRATION_COMMAND" >&2
  exit 1
}

if [[ "${ALLOW_PRODUCTION_MIGRATIONS:-0}" != "1" &&
      "${APP_ENV:-development}" == "production" ]]; then
  echo "[migration][error] Production migration requires ALLOW_PRODUCTION_MIGRATIONS=1." >&2
  exit 1
fi

# For golang-migrate, the command should be set to a wrapper that accepts
# the directory and database URL. Avoid printing DATABASE_URL because it
# may contain credentials.
"$MIGRATION_COMMAND" -path "$MIGRATION_DIR" -database "$DATABASE_URL" up

echo "[migration] Migration command completed."
