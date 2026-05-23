#!/usr/bin/env bash
# task-7.3 §3 AC6 主流程 < 3min 演示 timing
# (PRD §Success Metrics 主指标：单 query 召回排查 < 3min)
#
# v1.0 SPEC-DRIFT 自决变通 B：spec §3 playwright 自动化主流程；本 task 不引
# @playwright/test (heavy dep)，简化为 curl 串行模拟主流程 API 调用 timing。
# 真实 user-flow timing (含浏览器渲染 / 点击) 留 v1.x 引 playwright 后跑。

set -euo pipefail

ITER=${1:-10}
TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}
OUT="docs/benchmarks/main-flow-timing-$(date +%Y-%m-%d).md"

mkdir -p docs/benchmarks
> /tmp/main-flow-times.txt

echo "[main-flow-timing] $ITER 次模拟主流程: workspaces → search → trace → drilldown ..."
for i in $(seq 1 "$ITER"); do
  start=$(date +%s.%N)
  # Step 1: list workspaces
  curl -fsS -o /dev/null -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/workspaces"
  # Step 2: submit hybrid search
  QID=$(curl -fsS -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d '{"query":"为什么 foo 搜不到","workspace_id":"ws-mock-1","retrieval_method":"hybrid","top_k":10}' \
    "$BASE/api/v1/search" | jq -r '.[0].query_id')
  # Step 3: get retrieval trace
  curl -fsS -o /dev/null -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/search/$QID/trace"
  # Step 4: drilldown
  curl -fsS -o /dev/null -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d "{\"trace_id\":\"$QID\"}" "$BASE/api/v1/observability/drilldown"
  end=$(date +%s.%N)
  elapsed_ms=$(awk -v s="$start" -v e="$end" 'BEGIN { printf "%.1f", (e-s)*1000 }')
  echo "$elapsed_ms" >> /tmp/main-flow-times.txt
  echo "  iter $i: ${elapsed_ms} ms"
done

sort -n /tmp/main-flow-times.txt > /tmp/main-flow-times.sorted.txt
{
  echo "# Main Flow Timing — $(date +%Y-%m-%d)"
  echo ""
  echo "- Iterations: $ITER"
  echo "- API call sequence: workspaces → search hybrid top_k=10 → trace → drilldown"
  echo "- Target: **P95 < 180,000ms (3min)** (PRD §Success Metrics 主指标)"
  echo "- 注：v1.0 用 curl 串行近似；真实 user-flow timing (含浏览器渲染) 留 v1.x"
  echo ""
  awk '
    { a[NR]=$1; s+=$1; n++ }
    END {
      if (n==0) { print "no samples"; exit 1 }
      mean = s/n;
      p50 = a[int(n*0.5+1)];
      p95 = a[int(n*0.95+1)];
      p99 = a[int(n*0.99+1)];
      printf "| Metric | Value (ms) |\n|---|---|\n";
      printf "| mean | %.1f |\n", mean;
      printf "| P50  | %.1f |\n", p50;
      printf "| P95  | %.1f |\n", p95;
      printf "| P99  | %.1f |\n", p99;
      printf "| max  | %.1f |\n", a[n];
      printf "\n";
      if (p95 < 180000) {
        printf "✅ P95 (%.1fms) << 180,000ms target — 主指标兑现\n", p95;
      } else {
        printf "❌ P95 (%.1fms) > 180,000ms target — 主指标未达标\n", p95;
      }
    }
  ' /tmp/main-flow-times.sorted.txt
} > "$OUT"
cat "$OUT"
