#!/usr/bin/env bash
# 本地一键发版：测试 → 交叉编译 → 生成校验 → 打 tag → 创建 Release
#
#   ./release.sh v1.0.1
#   ./release.sh v1.0.1 "修了 xxx"
#
# 需要：go、git、gh（已登录）。GitHub Actions 那条路需要 workflow 权限，
# 没有权限时用这个脚本效果一样。
set -euo pipefail
cd "$(dirname "$0")"

VER="${1:-}"
if [ -z "$VER" ]; then
    echo "用法: ./release.sh v1.0.1 [版本说明]"
    exit 1
fi
case "$VER" in
    v*) ;;
    *) VER="v$VER" ;;
esac
NOTES="${2:-$VER}"

echo "==> 测试"
go vet ./...
go test ./...

echo "==> 交叉编译"
./build.sh

echo "==> 生成校验文件"
( cd dist && rm -f SHA256SUMS && sha256sum hint-* > SHA256SUMS && cat SHA256SUMS )

echo "==> 打 tag 并推送"
if git rev-parse "$VER" >/dev/null 2>&1; then
    echo "    tag $VER 已存在，跳过"
else
    git tag -a "$VER" -m "hint $VER"
fi
git push origin "$VER"

echo "==> 创建 Release"
gh release create "$VER" dist/* \
    --title "hint $VER" \
    --notes "$NOTES" \
    --latest

echo
echo "完成: https://github.com/$(gh repo view --json owner,name --jq '.owner.login + "/" + .name')/releases/tag/$VER"
