
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

SUITE="${1:-all}"
FAILED=0
RAN=0

run() {
  local label="$1"
  shift
  echo "[test] $label"
  RAN=$((RAN + 1))
  if "$@"; then
    echo "[test] PASS: $label"
  else
    echo "[test] FAIL: $label" >&2
    FAILED=$((FAILED + 1))
  fi
}

run_go_tests() {
  local found=0
  while IFS= read -r -d '' mod; do
    found=1
    local dir
    dir="$(dirname "$mod")"
    run "Go tests: $dir" bash -c 'cd "$1" && go test ./...' _ "$dir"
  done < <(find services -name go.mod -type f -print0 2>/dev/null || true)

  if [[ "$found" -eq 0 ]]; then
    echo "[test] No Go modules found under services."
  fi
}

run_python_tests() {
  if [[ -d tests/unit ]]; then
    run "Python unit tests" python3 -m unittest discover -s tests/unit -p 'test_*.py'
  else
    echo "[test] tests/unit is absent; skipping Python unit discovery."
  fi
}

run_frontend_tests() {
  command -v npm >/dev/null 2>&1 || {
    echo "[test] npm unavailable; skipping frontend tests."
    return 0
  }

  while IFS= read -r -d '' package_file; do
    local dir
    dir="$(dirname "$package_file")"
    if node -e 'const p=require(process.argv[1]); process.exit(p.scripts?.test ? 0 : 1)' "$ROOT_DIR/$package_file"; then
      run "Frontend tests: $dir" bash -c 'cd "$1" && npm test -- --run' _ "$dir"
    fi
  done < <(find apps -name package.json -type f -print0 2>/dev/null || true)
}

case "$SUITE" in
  all)
    run_go_tests
    run_python_tests
    run_frontend_tests
    ;;
  go)
    run_go_tests
    ;;
  python)
    run_python_tests
    ;;
  frontend)
    run_frontend_tests
    ;;
  unit|integration|contract)
    test_dir="tests/$SUITE"
    if [[ -d "$test_dir" ]]; then
      if find "$test_dir" -type f \( -name 'test_*.py' -o -name '*_test.go' -o -name '*.test.ts' -o -name '*.test.tsx' \) -print -quit | grep -q .; then
        echo "[test] Test files found in $test_dir, but no suite-specific runner is configured."
        echo "[test] Configure the runner for this directory before using this mode." >&2
        exit 2
      else
        echo "[test] No recognized test files found in $test_dir."
        exit 2
      fi
    else
      echo "[test][error] Directory not found: $test_dir" >&2
      exit 2
    fi
    ;;
  *)
    echo "Usage: $0 {all|go|python|frontend|unit|integration|contract}" >&2
    exit 2
    ;;
esac

echo "[test] Executed suites: $RAN; failures: $FAILED"
[[ "$FAILED" -eq 0 ]] || exit 1
