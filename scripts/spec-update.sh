#!/usr/bin/env bash
# Refresh spec/api.json from the published Nacos Admin API Swagger snapshot,
# record provenance in spec/SOURCE.json, then regenerate the operation table.
#
# New endpoints fail the chapter coverage check until spec/chapters.json is
# updated with their documentation chapter (docs/research/api-inventory.md).
set -euo pipefail

URL="${SWAGGER_URL:-https://nacos.io/swagger/admin/zh/api.json}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT

echo "fetching $URL"
curl -fsSL --retry 3 --max-time 60 "$URL" -o "$TMP"

python3 - "$TMP" "$ROOT/spec" "$URL" <<'PY'
import datetime, hashlib, json, os, sys

tmp, spec_dir, url = sys.argv[1], sys.argv[2], sys.argv[3]
raw = open(tmp, "rb").read()
try:
    doc = json.loads(raw)
except Exception as exc:  # noqa: BLE001
    sys.exit(f"downloaded swagger is not valid JSON: {exc}")
paths = doc.get("paths") or {}
if not paths:
    sys.exit("downloaded swagger has no paths")
version = (doc.get("info") or {}).get("version", "")
if not version:
    sys.exit("downloaded swagger has no info.version")

open(os.path.join(spec_dir, "api.json"), "wb").write(raw)
source = {
    "url": url,
    "version": version,
    "sha256": hashlib.sha256(raw).hexdigest(),
    "bytes": len(raw),
    "fetchedAt": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%d"),
    "note": "Nacos 3.x Admin API Swagger snapshot (paths /v3/admin/*)",
}
with open(os.path.join(spec_dir, "SOURCE.json"), "w") as fh:
    json.dump(source, fh, ensure_ascii=False, indent=2)
    fh.write("\n")
ops = sum(len(v) for v in paths.values())
print(f"wrote spec/api.json ({len(raw)} bytes, version {version}, {ops} operations)")
PY

cd "$ROOT"
go generate ./internal/spec
go test ./internal/spec/ -count=1
echo "spec updated; review git diff and update spec/chapters.json if endpoints changed"
