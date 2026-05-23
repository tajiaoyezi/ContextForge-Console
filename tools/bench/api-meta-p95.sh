#!/usr/bin/env bash
# task-7.3 §3 AC5 性能基准 — API 元数据接口 P95 < 200ms
# (PRD §Constraints 性能：普通元数据 GET 接口 P95 < 200ms)

set -euo pipefail

ITER=${1:-50}
TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}
OUT="docs/benchmarks/api-meta-p95.md"

mkdir -p docs/benchmarks
> /tmp/meta-bench.txt

echo "[bench:api-meta] $ITER 次 GET /api/v1/workspaces / /api/v1/jobs ..."
for i in $(seq 1 "$ITER"); do
  for path in /api/v1/workspaces /api/v1/jobs; do
    t=$(curl -fsS -o /dev/null -w "%{time_total}" -H "Authorization: Bearer $TOKEN" "$BASE$path" || echo "FAIL")
    [ "$t" = "FAIL" ] && continue
    awk -v t="$t" 'BEGIN { printf "%.1f\n", t * 1000 }' >> /tmp/meta-bench.txt
  done
done

sort -n /tmp/meta-bench.txt > /tmp/meta-bench.sorted.txt
{
  echo "# API Meta P95 — $(date +%Y-%m-%d)"
  echo ""
  echo "- Iterations: $ITER × 2 endpoints = $((ITER*2)) samples"
  echo "- Endpoints: GET /api/v1/workspaces, GET /api/v1/jobs"
  echo "- Target: **P95 < 200ms**"
  echo ""
  awk '
    { a[NR]=$1; s+=$1; n++ }
    END {
      if (n==0) { print "no samples"; exit 1 }
      printf "| Metric | Value (ms) |\n|---|---|\n";
      printf "| mean | %.1f |\n", s/n;
      printf "| P50  | %.1f |\n", a[int(n*0.5+1)];
      printf "| P95  | %.1f |\n", a[int(n*0.95+1)];
      printf "| P99  | %.1f |\n", a[int(n*0.99+1)];
      printf "| max  | %.1f |\n", a[n];
    }
  ' /tmp/meta-bench.sorted.txt
} > "$OUT"
cat "$OUT"
