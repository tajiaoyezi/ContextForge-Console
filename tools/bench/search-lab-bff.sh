#!/usr/bin/env bash
# task-4.2 §3 In Scope：Search Lab BFF 额外开销基准（PRD §Success Metrics 反指标 / R2）
#
# 用法：bash tools/bench/search-lab-bff.sh [iterations]
#   iterations 默认 50；MockAdapter 提供 0ms Core 耗时基线
#
# 输出：docs/benchmarks/search-lab-bff-baseline.md（带日期 + commit + 平均/P50/P95/P99 表格）
#
# v1.0 简化实现：本脚本测得是 curl 端到端 RTT（含 BFF handler + Mock adapter 0ms +
# 序列化），近似 BFF 额外开销基线。task-7.3 用真 Core 时重测 + 对比。
#
# 前置：console-api 在 127.0.0.1:8080 跑（CONSOLE_API_TOKEN 文件存在）。

set -euo pipefail

ITER=${1:-50}
TOKEN_FILE="${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token"
[ -f "$HOME/.contextforge-console/token" ] && TOKEN_FILE="$HOME/.contextforge-console/token"

if [ ! -f "$TOKEN_FILE" ]; then
  echo "❌ token 文件不存在 (期望 $TOKEN_FILE) — 先跑 console-api binary 让其生成 token"
  exit 1
fi
TOKEN="$(cat "$TOKEN_FILE")"

URL="http://127.0.0.1:8080/api/v1/search"
COMMIT="$(git rev-parse --short HEAD)"
DATE="$(date +%Y-%m-%d)"
OUT="docs/benchmarks/search-lab-bff-baseline.md"

# 探活
if ! curl -fsS -o /dev/null -H "Authorization: Bearer $TOKEN" "http://127.0.0.1:8080/healthz"; then
  echo "❌ console-api 未在 127.0.0.1:8080 跑 — 请先 'go -C console-api run ./cmd/console-api' 启动"
  exit 1
fi

echo "[bench] 测 $ITER 次 POST /api/v1/search ..."
> /tmp/search-bench.times.txt

for i in $(seq 1 "$ITER"); do
  t=$(curl -fsS -o /dev/null -w "%{time_total}" \
    -H "Authorization: Bearer $TOKEN" \
    -H 'Content-Type: application/json' \
    -d '{"query":"hello","workspace_id":"ws-mock-1","retrieval_method":"hybrid","top_k":10}' \
    "$URL" || echo "FAIL")
  if [ "$t" = "FAIL" ]; then
    echo "[bench] 第 $i 调失败"
    continue
  fi
  # curl time_total 是秒，转 ms 整数（去掉小数点 + scale）
  ms=$(awk -v t="$t" 'BEGIN { printf "%.1f", t * 1000 }')
  echo "$ms" >> /tmp/search-bench.times.txt
done

# 算 P50 / P95 / P99 / mean — 先用 sort -n 预排序（POSIX 通用，BusyBox/macOS BSD/git-bash mawk 均兼容）
# 再用 awk 按已排序行号取 P50/P95/P99（不依赖 gawk asort）
sort -n /tmp/search-bench.times.txt > /tmp/search-bench.sorted.txt

mkdir -p docs/benchmarks
{
  echo "# Search Lab BFF Baseline — $DATE"
  echo ""
  echo "- **Commit**: $COMMIT"
  echo "- **Iterations**: $ITER"
  echo "- **Mode**: Mock Adapter (0ms Core 耗时基线)"
  echo "- **Endpoint**: POST /api/v1/search （body: hybrid + top_k=10）"
  echo ""
  echo "## 耗时分布 (ms)"
  echo ""
  echo "| Metric | Value (ms) |"
  echo "|---|---|"
  awk '
    { a[NR]=$1; s+=$1; n++ }
    END {
      if (n == 0) { print "| (no samples) | - |"; exit 1 }
      mean = s/n;
      # 数组已由 sort -n 预排序，按行号取 — 不依赖 gawk asort
      p50_idx = int(n*0.5); if (p50_idx < 1) p50_idx = 1;
      p95_idx = int(n*0.95); if (p95_idx < 1) p95_idx = 1;
      p99_idx = int(n*0.99); if (p99_idx < 1) p99_idx = 1;
      printf "| mean | %.1f |\n", mean;
      printf "| P50  | %.1f |\n", a[p50_idx];
      printf "| P95  | %.1f |\n", a[p95_idx];
      printf "| P99  | %.1f |\n", a[p99_idx];
      printf "| max  | %.1f |\n", a[n];
      printf "| min  | %.1f |\n", a[1];
    }
  ' /tmp/search-bench.sorted.txt
  echo ""
  echo "## 阈值与上下文 (PRD §Constraints / R2)"
  echo ""
  echo "- v1.0 BFF 额外开销目标：P95 < 300ms（不含 Core 检索耗时）"
  echo "- 本 baseline 为 Phase 7 task-7.3 真 Core 验收对比基线（Mock=0ms Core）"
  echo "- 真 Core 验收脚本：tools/bench/search-lab-bff.sh 500 （task-7.3 §3）"
} > "$OUT"

echo ""
echo "[bench] ✅ 输出 $OUT ($(wc -l < /tmp/search-bench.times.txt) samples)"
echo ""
cat "$OUT"
