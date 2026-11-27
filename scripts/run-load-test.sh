
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

TARGET_URL="${TARGET_URL:-http://localhost:8080}"
LOAD_TEST_COMMAND="${LOAD_TEST_COMMAND:-}"
DURATION="${DURATION:-60s}"
VUS="${VUS:-10}"
DRY_RUN="${DRY_RUN:-1}"

[[ "$TARGET_URL" == http://localhost:* ||
   "$TARGET_URL" == http://127.0.0.1:* ||
   "$TARGET_URL" == http://127.0.0.1 ||
   "$TARGET_URL" == http://[::1]* ||
   "${ALLOW_NONLOCAL_LOAD_TEST:-0}" == "1" ]] || {
  echo "[load-test][error] Non-local target blocked. Set ALLOW_NONLOCAL_LOAD_TEST=1 only for an authorized test target." >&2
  exit 1
}

if [[ "$DRY_RUN" == "1" ]]; then
  echo "[load-test] Dry run"
  echo "Target: $TARGET_URL"
  echo "Duration: $DURATION"
  echo "Virtual users: $VUS"
  echo "Set DRY_RUN=0 and LOAD_TEST_COMMAND to execute the configured load tester."
  exit 0
fi

[[ -n "$LOAD_TEST_COMMAND" ]] || {
  echo "[load-test][error] LOAD_TEST_COMMAND is required when DRY_RUN=0." >&2
  exit 1
}

command -v "$LOAD_TEST_COMMAND" >/dev/null 2>&1 || {
  echo "[load-test][error] Load-test executable not found: $LOAD_TEST_COMMAND" >&2
  exit 1
}

"$LOAD_TEST_COMMAND" --target "$TARGET_URL" --duration "$DURATION" --vus "$VUS"
