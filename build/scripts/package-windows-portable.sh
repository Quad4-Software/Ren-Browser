#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: $0 <renbrowser.exe> <output.zip>" >&2
  exit 2
fi

exe="$1"
out="$2"

if [ ! -f "$exe" ]; then
  echo "package-windows-portable.sh: missing executable: $exe" >&2
  exit 1
fi

stage="$(mktemp -d "${TMPDIR:-/tmp}/renbrowser-portable.XXXXXX")"
cleanup() {
  rm -rf "$stage"
}
trap cleanup EXIT

mkdir -p "$stage/renbrowser-windows-amd64-portable"
cp "$exe" "$stage/renbrowser-windows-amd64-portable/renbrowser.exe"
: > "$stage/renbrowser-windows-amd64-portable/portable"

mkdir -p "$(dirname "$out")"
out="$(cd "$(dirname "$out")" && pwd)/$(basename "$out")"
rm -f "$out"
(
  cd "$stage"
  if command -v zip >/dev/null 2>&1; then
    zip -qr "$out" renbrowser-windows-amd64-portable
  else
    python3 - "$out" <<'PY'
import os, sys, zipfile
out = sys.argv[1]
root = "renbrowser-windows-amd64-portable"
with zipfile.ZipFile(out, "w", compression=zipfile.ZIP_DEFLATED) as zf:
    for dirpath, _, filenames in os.walk(root):
        for name in filenames:
            path = os.path.join(dirpath, name)
            zf.write(path, path)
PY
  fi
)
