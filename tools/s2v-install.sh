#!/usr/bin/env bash
# tools/s2v-install.sh — S2V 聚合安装脚本（task-1.1 / AC1）
#
# 适配前后端分离 monorepo 的分阶段 greenfield（adapter §Commands · Install 槽位）：
#   - console-api/ 存在且有 go.mod      → (cd console-api && go mod download)
#   - console-web/ 存在且有 package.json → pnpm -C console-web install
#   - 目录 / 配置文件不存在              → 跳过该模块并打印 "已跳过 (skip ...)"
#   - 任一已执行子命令非零退出           → 脚本以非零退出（不吞错），失败累积后统一返回
set -u
RC=0

if [ -d console-api ] && [ -f console-api/go.mod ]; then
  echo "[s2v-install] console-api: go mod download"
  ( cd console-api && go mod download ) || RC=1
else
  echo "[s2v-install] console-api: 已跳过 (skip — 无 console-api/ 或 console-api/go.mod)"
fi

if [ -d console-web ] && [ -f console-web/package.json ]; then
  echo "[s2v-install] console-web: pnpm -C console-web install"
  pnpm -C console-web install || RC=1
else
  echo "[s2v-install] console-web: 已跳过 (skip — 无 console-web/ 或 console-web/package.json)"
fi

exit "$RC"
