
#!/usr/bin/env bash
set -Eeuo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

SCHEMA_DIR="${SCHEMA_DIR:-schemas/events}"
OUTPUT="${OUTPUT:-generated/event-schema-index.json}"

[[ -d "$SCHEMA_DIR" ]] || {
  echo "[events][error] Schema directory not found: $SCHEMA_DIR" >&2
  exit 1
}

command -v python3 >/dev/null 2>&1 || {
  echo "[events][error] Python 3 is required." >&2
  exit 1
}

python3 - "$SCHEMA_DIR" "$OUTPUT" <<'PY'
import json
import pathlib
import sys

root = pathlib.Path(sys.argv[1]).resolve()
output = pathlib.Path(sys.argv[2])
files = sorted(
    p for p in root.rglob("*")
    if p.is_file() and p.suffix.lower() in {".json", ".yaml", ".yml"}
)

if not files:
    raise SystemExit(f"No JSON/YAML event schemas found under {root}")

entries = []
for path in files:
    if path.suffix.lower() == ".json":
        try:
            with path.open(encoding="utf-8") as stream:
                json.load(stream)
        except (json.JSONDecodeError, OSError) as exc:
            raise SystemExit(f"Invalid JSON schema {path}: {exc}") from exc

    entries.append({
        "path": path.relative_to(root).as_posix(),
        "format": path.suffix.lower().lstrip("."),
        "size_bytes": path.stat().st_size,
    })

output.parent.mkdir(parents=True, exist_ok=True)
output.write_text(
    json.dumps({"schema_root": root.name, "schemas": entries}, indent=2) + "\n",
    encoding="utf-8",
)
print(f"Indexed {len(entries)} schema files into {output}")
PY
