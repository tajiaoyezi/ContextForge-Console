#!/usr/bin/env bash
# tools/s2v-install.sh — S2V 聚合安装脚本（task-1.1 / AC1）
# adapter §Commands · Install 槽位。模块腿语义见 tools/lib/s2v-leg.sh。
set -u
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/lib/s2v-leg.sh
source "$DIR/lib/s2v-leg.sh"
RC=0

s2v_leg console-api console-api/go.mod s2v-install "go mod download" \
  bash -c 'cd console-api && go mod download' || RC=1

s2v_leg console-web console-web/package.json s2v-install "pnpm -C console-web install" \
  pnpm -C console-web install || RC=1

exit "$RC"
