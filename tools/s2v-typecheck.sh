#!/usr/bin/env bash
# tools/s2v-typecheck.sh — S2V 聚合类型检查脚本（task-1.1 / AC2）
#
# adapter §Commands · Typecheck 槽位：
#   - console-api/ 存在且有 go.mod      → (cd console-api && go vet ./...)
#   - console-web/ 存在且有 package.json → pnpm -C console-web tsc --noEmit
#   - 目录 / 配置不存在                  → 跳过并打印
#   - 任一已执行子命令非零               → 脚本非零退出（不吞错）
set -u
RC=0

if [ -d console-api ] && [ -f console-api/go.mod ]; then
  echo "[s2v-typecheck] console-api: go vet ./..."
  ( cd console-api && go vet ./... ) || RC=1
else
  echo "[s2v-typecheck] console-api: 已跳过 (skip — 无 console-api/ 或 console-api/go.mod)"
fi

if [ -d console-web ] && [ -f console-web/package.json ]; then
  echo "[s2v-typecheck] console-web: pnpm -C console-web tsc --noEmit"
  pnpm -C console-web tsc --noEmit || RC=1
else
  echo "[s2v-typecheck] console-web: 已跳过 (skip — 无 console-web/ 或 console-web/package.json)"
fi

exit "$RC"
