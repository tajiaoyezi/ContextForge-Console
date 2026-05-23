#!/usr/bin/env bash
# task-7.3 §3 AC5 性能基准 — POST /api/v1/jobs 创建任务 P95 < 500ms

set -euo pipefail

ITER=${1:-50}
TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}
OUT="docs/benchmarks/job-create-p95.md"

mkdir -p docs/benchmarks
> /tmp/job-bench.txt

echo "[bench:job-create] $ITER 次 POST /api/v1/jobs ..."
for i in $(seq 1 "$ITER"); do
  t=$(curl -fsS -o /dev/null -w "%{time_total}" -X POST \
    -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d '{"workspace_id":"ws-mock-1"}' "$BASE/api/v1/jobs" || echo "FAIL")
  [ "$t" = "FAIL" ] && continue
  awk -v t="$t" 'BEGIN { printf "%.1f\n", t * 1000 }' >> /tmp/job-bench.txt
done

sort -n /tmp/job-bench.txt > /tmp/job-bench.sorted.txt
{
  echo "# Job Create P95 — $(date +%Y-%m-%d)"
  echo ""
  echo "- Iterations: $ITER"
  echo "- Endpoint: POST /api/v1/jobs"
  echo "- Target: **P95 < 500ms**"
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
  ' /tmp/job-bench.sorted.txt
} > "$OUT"
cat "$OUT"
