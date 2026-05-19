#!/usr/bin/env bash
# tools/s2v-typecheck.sh — S2V 聚合类型检查脚本（task-1.1 / AC2）
# adapter §Commands · Typecheck 槽位。模块腿语义见 tools/lib/s2v-leg.sh。
set -u
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/lib/s2v-leg.sh
source "$DIR/lib/s2v-leg.sh"
RC=0

s2v_leg console-api console-api/go.mod s2v-typecheck "go vet ./..." \
  bash -c 'cd console-api && go vet ./...' || RC=1

s2v_leg console-web console-web/package.json s2v-typecheck "pnpm -C console-web exec tsc --noEmit" \
  pnpm -C console-web exec tsc --noEmit || RC=1

exit "$RC"
