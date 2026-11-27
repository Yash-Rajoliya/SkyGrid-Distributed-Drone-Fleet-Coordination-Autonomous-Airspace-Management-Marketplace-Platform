
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

REQUIRE_ALL_LINTERS="${REQUIRE_ALL_LINTERS:-0}"
FAILURES=0
CHECKS=0

run() {
  local label="$1"
  shift
  CHECKS=$((CHECKS + 1))
  echo "[lint] $label"
  if "$@"; then
    echo "[lint] PASS: $label"
  else
    echo "[lint] FAIL: $label" >&2
    FAILURES=$((FAILURES + 1))
  fi
}

missing() {
  echo "[lint] SKIP: $1 not installed."
  if [[ "$REQUIRE_ALL_LINTERS" == "1" ]]; then
    FAILURES=$((FAILURES + 1))
  fi
}

if command -v gofmt >/dev/null 2>&1; then
  while IFS= read -r -d '' file; do
    if ! gofmt -d "$file" | grep -q .; then
      :
    else
      echo "[lint] gofmt differences in $file" >&2
      FAILURES=$((FAILURES + 1))
    fi
    CHECKS=$((CHECKS + 1))
  done < <(find services -name '*.go' -type f -print0 2>/dev/null || true)
else
  missing gofmt
fi

if command -v golangci-lint >/dev/null 2>&1; then
  while IFS= read -r -d '' mod; do
    dir="$(dirname "$mod")"
    run "golangci-lint: $dir" bash -c 'cd "$1" && golangci-lint run' _ "$dir"
  done < <(find services -name go.mod -type f -print0 2>/dev/null || true)
else
  missing golangci-lint
fi

if command -v ruff >/dev/null 2>&1; then
  run "Ruff Python lint" ruff check services simulator tests
else
  missing ruff
fi

if command -v npm >/dev/null 2>&1; then
  while IFS= read -r -d '' package_file; do
    dir="$(dirname "$package_file")"
    if node -e 'process.exit(require(process.argv[1]).scripts?.lint ? 0 : 1)' "$ROOT_DIR/$package_file"; then
      run "Frontend lint: $dir" bash -c 'cd "$1" && npm run lint' _ "$dir"
    fi
  done < <(find apps -name package.json -type f -print0 2>/dev/null || true)
else
  missing npm
fi

echo "[lint] Checks: $CHECKS; failures: $FAILURES"
[[ "$FAILURES" -eq 0 ]]
