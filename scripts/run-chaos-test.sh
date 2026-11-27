
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

SCENARIO="${1:-}"
CHAOS_COMMAND="${CHAOS_COMMAND:-}"
DRY_RUN="${DRY_RUN:-1}"
APP_ENV="${APP_ENV:-development}"

case "$SCENARIO" in
  network-partition|service-restart|kafka-unavailable|database-latency|regional-outage)
    ;;
  *)
    echo "Usage: $0 {network-partition|service-restart|kafka-unavailable|database-latency|regional-outage}" >&2
    exit 2
    ;;
esac

if [[ "$APP_ENV" == "production" ]]; then
  echo "[chaos][error] This script does not run chaos experiments in production." >&2
  exit 1
fi

if [[ "$DRY_RUN" == "1" ]]; then
  echo "[chaos] DRY RUN: scenario=$SCENARIO"
  echo "[chaos] No fault will be injected."
  echo "[chaos] Configure CHAOS_COMMAND and DRY_RUN=0 in an isolated test environment."
  exit 0
fi

[[ -n "$CHAOS_COMMAND" ]] || {
  echo "[chaos][error] CHAOS_COMMAND is required." >&2
  exit 1
}

command -v "$CHAOS_COMMAND" >/dev/null 2>&1 || {
  echo "[chaos][error] Chaos runner not found: $CHAOS_COMMAND" >&2
  exit 1
}

[[ "${CHAOS_APPROVED:-0}" == "1" ]] || {
  echo "[chaos][error] Set CHAOS_APPROVED=1 after confirming the test environment." >&2
  exit 1
}

"$CHAOS_COMMAND" --scenario "$SCENARIO" --environment "$APP_ENV"
