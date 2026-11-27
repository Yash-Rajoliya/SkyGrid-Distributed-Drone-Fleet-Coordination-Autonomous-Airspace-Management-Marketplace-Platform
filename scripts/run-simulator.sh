
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SIMULATOR_DIR="$ROOT_DIR/simulator"

COMPONENT="${1:-scenario-runner}"
shift || true

case "$COMPONENT" in
  drone-simulator|fleet-generator|mission-generator|telemetry-generator|weather-simulator|traffic-simulator|failure-injector|autonomy-simulator|scenario-runner|replay-engine)
    ENTRY="$SIMULATOR_DIR/$COMPONENT/main.py"
    ;;
  *)
    echo "Usage: $0 {drone-simulator|fleet-generator|mission-generator|telemetry-generator|weather-simulator|traffic-simulator|failure-injector|autonomy-simulator|scenario-runner|replay-engine} [args...]" >&2
    exit 2
    ;;
esac

[[ -f "$ENTRY" ]] || {
  echo "[simulator][error] Entry point not found: $ENTRY" >&2
  exit 1
}

exec python3 "$ENTRY" "$@"
