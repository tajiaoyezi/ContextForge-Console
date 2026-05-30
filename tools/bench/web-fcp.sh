#!/usr/bin/env bash
# task-7.5 (审计 P3) —— 真实 FCP：headless Playwright 测前端首屏 First Contentful Paint
# (chromium performance paint timing)，替原 v1.0 curl HTML round-trip 近似。
# (PRD §Constraints 性能：FCP < 3s；task-7.3 AC5)
#
# 前置：console-web stack 已起（默认 :3000；CONSOLE_WEB_URL 覆盖）+ chromium 已装
#       (npx playwright install chromium)。manual-only（不进 CI；同既有 e2e）。
# 用法：bash tools/bench/web-fcp.sh

set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd) # repo root（脚本在 tools/bench/）
BASE=${CONSOLE_WEB_URL:-http://localhost:3000}
OUT="$ROOT/docs/benchmarks/web-fcp.md"
mkdir -p "$ROOT/docs/benchmarks"

echo "[bench:web-fcp] 真浏览器 Playwright FCP @ $BASE ..."
# 跑 FCP spec（cwd=console-web，playwright.config 在此）
if ! PWOUT=$(cd "$ROOT/console-web" && PLAYWRIGHT_BASE_URL="$BASE" pnpm exec playwright test e2e/fcp.spec.ts --reporter=list 2>&1); then
  echo "$PWOUT"
  echo "[bench:web-fcp] FAIL —— 确认 console-web stack 已起 ($BASE) + chromium 已装"
  exit 1
fi
echo "$PWOUT"

# 解析 [fcp] <path> = <ms>ms 行 → 写 benchmark doc
{
  echo "# Web FCP (real, Playwright paint timing) — $(date +%Y-%m-%d)"
  echo ""
  echo "- 真实浏览器 First Contentful Paint（chromium，performance paint timing），替 v1.0 curl HTML round-trip 近似（task-7.5）。"
  echo "- Target: **< 3s** (3000ms)（PRD §Constraints / task-7.3 AC5）"
  echo ""
  echo "| Route | FCP (ms) |"
  echo "|---|---|"
  echo "$PWOUT" | grep -oE '\[fcp\] [^ ]+ = [0-9.]+ms' | sed -E 's/\[fcp\] ([^ ]+) = ([0-9.]+)ms/| \1 | \2 |/'
} >"$OUT"
echo "[bench:web-fcp] → $OUT"
cat "$OUT"
