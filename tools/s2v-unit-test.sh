#!/usr/bin/env bash
# tools/s2v-unit-test.sh — S2V 聚合单元测试脚本（task-1.1 / AC3-AC5）
#
# adapter §Commands · Unit Test 槽位（§9 Verification unit-test 入口）。三腿：
#   leg0 self-test : tools/test/s2v-scripts.test.sh 存在 → 跑 tooling 自测
#                    （S2V_SELFTEST_GUARD=1 防自测沙箱内再调本脚本时无限递归）
#   leg1 console-api: 存在且有 go.mod      → (cd console-api && go test ./...)
#   leg2 console-web: 存在且有 package.json → pnpm -C console-web test
#   目录/配置不存在 → 跳过并打印；任一已执行子命令非零 → 脚本非零退出（不吞错）
set -u
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RC=0

# leg0：tooling 自测（仅未设 guard 且测试文件存在时跑；guard 防递归）
if [ -z "${S2V_SELFTEST_GUARD:-}" ] && [ -f "$DIR/test/s2v-scripts.test.sh" ]; then
  echo "[s2v-unit-test] tooling self-test: $DIR/test/s2v-scripts.test.sh"
  S2V_SELFTEST_GUARD=1 bash "$DIR/test/s2v-scripts.test.sh" || RC=1
fi

if [ -d console-api ] && [ -f console-api/go.mod ]; then
  echo "[s2v-unit-test] console-api: go test ./..."
  ( cd console-api && go test ./... ) || RC=1
else
  echo "[s2v-unit-test] console-api: 已跳过 (skip — 无 console-api/ 或 console-api/go.mod)"
fi

if [ -d console-web ] && [ -f console-web/package.json ]; then
  echo "[s2v-unit-test] console-web: pnpm -C console-web test"
  pnpm -C console-web test || RC=1
else
  echo "[s2v-unit-test] console-web: 已跳过 (skip — 无 console-web/ 或 console-web/package.json)"
fi

exit "$RC"
