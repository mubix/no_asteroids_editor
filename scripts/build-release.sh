#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
release_version="${1:-dev}"
if [[ ! "$release_version" =~ ^[A-Za-z0-9._-]+$ ]]; then
  echo 'Version may contain only letters, numbers, dots, underscores and hyphens.' >&2
  exit 1
fi
mkdir -p dist
for release_arch in amd64 arm64; do
  release_name="no-asteroids-editor-windows-${release_arch}"
  release_stage="$(mktemp -d)"
  trap 'rm -rf "$release_stage"' EXIT
  CGO_ENABLED=0 GOOS=windows GOARCH="$release_arch" go build -trimpath \
    -ldflags "-s -w -X main.version=${release_version}" \
    -o "$release_stage/no-asteroids-editor.exe" ./cmd/no-asteroids-editor
  cp README.md LICENSE "$release_stage/"
  mkdir -p "$release_stage/docs"
  cp docs/SAVE_FORMAT.md "$release_stage/docs/"
  cp -R docs/screenshots "$release_stage/docs/"
  python3 - "$release_stage" "dist/${release_name}.zip" <<'PY'
import pathlib, sys, zipfile
root = pathlib.Path(sys.argv[1])
with zipfile.ZipFile(sys.argv[2], 'w', zipfile.ZIP_DEFLATED, compresslevel=9) as out:
    for file in sorted(root.rglob('*')):
        if file.is_file():
            out.write(file, file.relative_to(root))
PY
  rm -rf "$release_stage"
  trap - EXIT
done
python3 - <<'PY'
import hashlib, pathlib
root = pathlib.Path('dist')
names = [f'no-asteroids-editor-windows-{arch}.zip' for arch in ('amd64', 'arm64')]
(root / 'SHA256SUMS.txt').write_text(''.join(
    f'{hashlib.sha256((root / name).read_bytes()).hexdigest()}  {name}\n'
    for name in names), encoding='utf-8')
PY
