#!/usr/bin/env bash
# 交叉编译各平台单文件二进制到 dist/
set -euo pipefail
cd "$(dirname "$0")"

VER=$(sed -n 's/^const version = "\(.*\)"/\1/p' main.go | head -1)
echo "hint $VER"

mkdir -p dist
rm -f dist/hint* 2>/dev/null || true

targets=(
  "windows/amd64"
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
)

build() {
  local goos=$1 goarch=$2 out
  out="dist/hint-${goos}-${goarch}"
  [ "$goos" = "windows" ] && out="${out}.exe"
  GOOS=$goos GOARCH=$goarch CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w" -o "$out" .
  printf '  %-28s %s\n' "$(basename "$out")" "$(du -h "$out" | cut -f1)"
}

for t in "${targets[@]}"; do
  build "${t%/*}" "${t#*/}"
done
echo "done -> dist/  （本机调试：go build -o hint .）"
