#!/usr/bin/env bash
# tools/s2v-unit-test.sh — S2V 聚合单元测试脚本（task-1.1 / AC3-AC5）
# adapter §Commands · Unit Test 槽位（§9 Verification unit-test 入口）。
# leg0 self-test（S2V_SELFTEST_GUARD 防递归）+ console-api/console-web 模块腿。
# 模块腿语义见 tools/lib/s2v-leg.sh。
set -u
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/lib/s2v-leg.sh
source "$DIR/lib/s2v-leg.sh"
RC=0

# leg0：tooling 自测（仅未设 guard 且测试存在时跑；guard 防自测沙箱内递归调本脚本）
if [ -z "${S2V_SELFTEST_GUARD:-}" ] && [ -f "$DIR/test/s2v-scripts.test.sh" ]; then
  echo "[s2v-unit-test] tooling self-test: $DIR/test/s2v-scripts.test.sh"
  S2V_SELFTEST_GUARD=1 bash "$DIR/test/s2v-scripts.test.sh" || RC=1
fi

s2v_leg console-api console-api/go.mod s2v-unit-test "go test ./..." \
  bash -c 'cd console-api && go test ./...' || RC=1

s2v_leg console-web console-web/package.json s2v-unit-test "pnpm -C console-web test" \
  pnpm -C console-web test || RC=1

exit "$RC"
