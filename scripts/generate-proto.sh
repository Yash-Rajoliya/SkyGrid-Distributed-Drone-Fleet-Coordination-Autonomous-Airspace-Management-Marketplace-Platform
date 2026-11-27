
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROTO_ROOT="${PROTO_ROOT:-$ROOT_DIR/proto}"
GO_OUT="${GO_OUT:-$ROOT_DIR/generated/go}"
PYTHON_OUT="${PYTHON_OUT:-$ROOT_DIR/generated/python}"

command -v protoc >/dev/null 2>&1 || {
  echo "[proto][error] protoc is required." >&2
  exit 1
}

[[ -d "$PROTO_ROOT" ]] || {
  echo "[proto][error] Proto directory not found: $PROTO_ROOT" >&2
  exit 1
}

mapfile -d '' PROTO_FILES < <(find "$PROTO_ROOT" -name '*.proto' -type f -print0 | sort -z)
((${#PROTO_FILES[@]} > 0)) || {
  echo "[proto][error] No .proto files found under $PROTO_ROOT." >&2
  exit 1
}

command -v protoc-gen-go >/dev/null 2>&1 || {
  echo "[proto][error] Install protoc-gen-go and add it to PATH." >&2
  exit 1
}

command -v protoc-gen-go-grpc >/dev/null 2>&1 || {
  echo "[proto][error] Install protoc-gen-go-grpc and add it to PATH." >&2
  exit 1
}

mkdir -p "$GO_OUT"

# Go generation uses source-relative paths. Proto files should declare
# go_package options matching the intended module import paths.
protoc \
  -I "$PROTO_ROOT" \
  --go_out="$GO_OUT" \
  --go_opt=paths=source_relative \
  --go-grpc_out="$GO_OUT" \
  --go-grpc_opt=paths=source_relative \
  "${PROTO_FILES[@]}"

if command -v python3 >/dev/null 2>&1 &&
   python3 -c 'import grpc_tools.protoc' >/dev/null 2>&1; then
  mkdir -p "$PYTHON_OUT"
  python3 -m grpc_tools.protoc \
    -I "$PROTO_ROOT" \
    --python_out="$PYTHON_OUT" \
    --grpc_python_out="$PYTHON_OUT" \
    "${PROTO_FILES[@]}"
else
  echo "[proto] Python grpcio-tools not installed; Python generation skipped."
fi

echo "[proto] Generation complete. Review generated files and imports."
