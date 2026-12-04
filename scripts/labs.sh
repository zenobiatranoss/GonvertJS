#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO2JS="${GO2JS:-$ROOT/bin/go2js}"
if [ ! -x "$GO2JS" ]; then
  mkdir -p "$ROOT/bin"
  (cd "$ROOT" && go build -o "$GO2JS" ./cmd/go2js)
fi

WORK="${WORK:-/tmp/go2js-labs}"
rm -rf "$WORK"
mkdir -p "$WORK"

run_lab() {
  local name="$1"
  local dir="$ROOT/tests/labs/$name"
  local w="$WORK/$name"
  mkdir -p "$w"
  cp "$dir"/main.go "$w"/
  cp "$dir"/go.mod "$w"/
  if [ -f "$dir/go.sum" ]; then cp "$dir/go.sum" "$w"/; fi
  (cd "$w" && GOPROXY="${GOPROXY:-https://proxy.golang.org}" go mod tidy >/dev/null 2>&1)
  (cd "$w" && go run . > go.txt)
  (cd "$w" && "$GO2JS" -module commonjs -o out.js . >/dev/null)
  (cd "$w" && node out.js > js.txt)
  if ! diff -u "$w/go.txt" "$w/js.txt"; then
    echo "FAIL: $name"
    return 1
  fi
  echo "OK: $name"
}

for lab in pflag cobra uuid semver mapstructure yaml mapstructure_v2 viper go_cmp logrus runewidth toml; do
  run_lab "$lab"
done
