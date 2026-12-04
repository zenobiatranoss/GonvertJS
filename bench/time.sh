#!/usr/bin/env bash
# Measures each benchmark program twice: once as a native Go binary, once
# compiled by go2js and run under Node. Wall time is measured outside the
# program, so the numbers do not depend on time.Now. go run is not used for the
# baseline because its compile time would be measured as if it were runtime.
#
#   GO2JS=bin/go2js ./bench/time.sh
#
# A benchmark that takes longer than TIMEOUT seconds (default 120) is reported
# as timed out rather than as a number.
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
GO2JS="${GO2JS:-$ROOT/bin/go2js}"
TIMEOUT="${TIMEOUT:-120}"
OUT="$HERE/out"
mkdir -p "$OUT" "$OUT/native"

if [ ! -x "$GO2JS" ]; then
  (cd "$ROOT" && go build -o "$GO2JS" ./cmd/go2js)
fi

measure() {
  local start end
  start=$(date +%s%N)
  "$@" >/dev/null 2>&1
  end=$(date +%s%N)
  echo $(( (end - start) / 1000000 ))
}

printf '| Benchmark | Go (ms) | go2js+node (ms) | Ratio |\n|---|---:|---:|---:|\n'

for dir in "$HERE"/*/; do
  name=$(basename "$dir")
  [ -f "$dir/main.go" ] || continue

  (cd "$dir" && go build -o "$OUT/native/$name" .) || {
    printf '| %s | build failed | - | - |\n' "$name"
    continue
  }

  go_ms=$(measure timeout "$TIMEOUT" "$OUT/native/$name")
  [ -z "$go_ms" ] && go_ms="-"

  (cd "$dir" && "$GO2JS" -module commonjs -o "$OUT/$name.js" . >/dev/null 2>&1) || {
    printf '| %s | %s | compile failed | - |\n' "$name" "$go_ms"
    continue
  }

  js_ms=$(measure timeout "$TIMEOUT" node "$OUT/$name.js")
  [ -z "$js_ms" ] && js_ms="-"

  if [ "$go_ms" = "-" ] || [ "$js_ms" = "-" ]; then
    ratio="-"
  else
    ratio=$(awk -v a="$js_ms" -v b="$go_ms" 'BEGIN { if (b > 0) printf "%.1fx", a/b; else printf "-" }')
  fi
  printf '| %s | %s | %s | %s |\n' "$name" "$go_ms" "$js_ms" "$ratio"
done
