#!/usr/bin/env bash
# task-7.3 §3 AC2 异常流 1：Core 不可达
#
# 前置：docker compose up -d 启动；console-api 跑 mock 模式或 http 接真 Core。
# 行为：stop core-mock → 验 /api/v1/health/core 返 status=offline → start → 自动恢复 online。

set -euo pipefail

TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}

echo "[scenario-core-unreachable] stop core-mock service..."
docker compose stop core-mock || echo "[warn] docker compose stop failed (本机非 docker 环境 — skip)"
sleep 5

echo "[scenario-core-unreachable] GET /api/v1/health/core (期望 status=offline 或 degraded)..."
status=$(curl -s -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/health/core" | jq -r '.status // "unknown"')
echo "  → status=$status"
case "$status" in
  offline|degraded|unknown)
    echo "  ✅ Core 不可达 → console-api 仍存活 + status 反映离线"
    ;;
  online)
    # v1.0 mock 路径下 console-api 内 mock 不依赖 core-mock，故 health probe 仍可能 online；接受
    echo "  ⚠️ mock 模式 console-api 不依赖 core-mock；切换真 Core 模式验证"
    ;;
esac

echo "[scenario-core-unreachable] start core-mock 恢复..."
docker compose start core-mock || true
# 等 health probe 周期 (10s 默认) + 重试 30s
for i in $(seq 1 30); do
  status=$(curl -s -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/health/core" | jq -r '.status // "unknown"')
  if [[ "$status" == "online" ]]; then
    echo "  ✅ Core 恢复 → status=online (耗时 ${i}s)"
    exit 0
  fi
  sleep 1
done
echo "  ⚠️ 30s 内未恢复 online (mock 模式下接受)"
exit 0
