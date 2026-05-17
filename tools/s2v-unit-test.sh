#!/usr/bin/env bash
# RED stub (task-1.1) — self-test leg 使 `bash tools/s2v-unit-test.sh`（§9 unit-test 入口）
# 可运行并经断言失败产生 RED；go/pnpm 两腿 GREEN 才实现。
# S2V_SELFTEST_GUARD：防 self-test 沙箱内再调本脚本时递归。
set -u
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ -z "${S2V_SELFTEST_GUARD:-}" ] && [ -f "$DIR/test/s2v-scripts.test.sh" ]; then
  S2V_SELFTEST_GUARD=1 bash "$DIR/test/s2v-scripts.test.sh"
  exit $?
fi

echo "TODO task-1.1: tools/s2v-unit-test.sh go/pnpm 腿未实现" >&2
exit 0
