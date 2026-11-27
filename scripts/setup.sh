
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

log() { printf '[setup] %s\n' "$*"; }
die() { printf '[setup][error] %s\n' "$*" >&2; exit 1; }
has() { command -v "$1" >/dev/null 2>&1; }

log "Checking required tools..."

for tool in git make go python3; do
  has "$tool" || die "Required tool not found: $tool"
done

if ! has node && ! has npm; then
  log "Node.js/npm not detected; frontend setup will be skipped."
fi

if has docker; then
  log "Docker detected."
else
  log "Docker not detected; container-based workflows will be unavailable."
fi

if has protoc; then
  log "Protocol Buffers compiler detected: $(protoc --version)"
else
  log "protoc not detected; install it before generating protobuf code."
fi

if [[ ! -f .env ]]; then
  if [[ -f .env.example ]]; then
    cp .env.example .env
    log "Created .env from .env.example. Review values before running services."
  else
    log "No .env.example found; skipping environment file creation."
  fi
else
  log "Existing .env preserved."
fi

# Install Go modules for services that declare a go.mod.
while IFS= read -r -d '' mod; do
  service_dir="$(dirname "$mod")"
  log "Downloading Go dependencies in $service_dir"
  (cd "$service_dir" && go mod download)
done < <(find services -name go.mod -type f -print0 2>/dev/null || true)

# Install Python dependencies only when a requirements file exists.
while IFS= read -r -d '' req; do
  project_dir="$(dirname "$req")"
  log "Python dependency file found: $req"
  log "Install manually or in a virtual environment: python3 -m pip install -r \"$req\""
done < <(find services simulator -name requirements.txt -type f -print0 2>/dev/null || true)

# Install frontend dependencies only where package.json exists.
if has npm; then
  while IFS= read -r -d '' package_file; do
    frontend_dir="$(dirname "$package_file")"
    if [[ -f "$frontend_dir/package-lock.json" ]]; then
      log "Installing locked npm dependencies in $frontend_dir"
      (cd "$frontend_dir" && npm ci)
    else
      log "No package-lock.json in $frontend_dir; skipping reproducible install."
    fi
  done < <(find apps -name package.json -type f -print0 2>/dev/null || true)
fi

log "Setup checks complete."
log "Review .env, tool versions, and service-specific prerequisites before starting."
