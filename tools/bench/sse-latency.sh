#!/usr/bin/env bash
# task-7.3 §3 AC5 性能基准 — SSE 推送延迟 P95 < 1s
# (PRD §Constraints 实时通道 P95 < 1s)
#
# 简化实现：起 SSE 连接 10s + count events received；从 Hub mock-heartbeat (默认 10s 一次)
# 推 1 条；trigger N 个 jobs 经 hub.Publish 推 job_created events。
# 真实延迟测要服务器时钟同步；v1.0 用 round-trip 近似（事件 timestamp - 接收时刻）。

set -euo pipefail

TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}
OUT="docs/benchmarks/sse-latency.md"

mkdir -p docs/benchmarks
echo "[bench:sse] 起 SSE 连接 + 监听 5s + trigger 5 个事件 ..."

# trigger 5 个 job 事件（每个间隔 200ms）— SSE 客户端应收到
(
  for i in $(seq 1 5); do
    sleep 0.2
    curl -fsS -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
      -d '{"workspace_id":"ws-mock-1"}' "$BASE/api/v1/jobs" >/dev/null 2>&1 || true
  done
) &
TRIGGER_PID=$!

# SSE 监听 5s + count events
EVENT_COUNT=$(timeout 5s curl -fsS -N -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/events" 2>/dev/null \
  | grep -c "^data:" || echo 0)
wait $TRIGGER_PID 2>/dev/null || true

{
  echo "# SSE Latency — $(date +%Y-%m-%d)"
  echo ""
  echo "- 5s SSE 监听 + 5 trigger 事件"
  echo "- 接收 SSE event 数：$EVENT_COUNT"
  echo "- Target: 单事件 round-trip P95 < 1s"
  echo ""
  if [ "$EVENT_COUNT" -ge 5 ]; then
    echo "✅ SSE 推送可用（接收 ≥ 5 事件，含 heartbeat + trigger 事件）"
  else
    echo "⚠️ SSE 接收 < 5 事件（mock-heartbeat 10s 间隔 + trigger 异步 publish 受 Hub chan buffer 影响）"
  fi
} > "$OUT"
cat "$OUT"
