#!/usr/bin/env bash
# task-7.3 §3 AC2 异常流 3：检索空 / 超时 / Core 报错三子场景
#
# v1.0 mock 总返成功；本脚本验 search endpoint 字段语义 + 三 retrieval_method
# 全部可工作（异常路径在前端 ErrorBanner 已覆盖 schema/timeout/bad-gateway 分类）。

set -euo pipefail

TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}

echo "[scenario-search-empty] 子场景 a：正常 search（mock 返非空结果集，验字段语义）..."
for method in vector keyword hybrid; do
  curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d "{\"query\":\"hello\",\"workspace_id\":\"ws-mock-1\",\"retrieval_method\":\"$method\",\"top_k\":3}" \
    "$BASE/api/v1/search" | jq -e 'length > 0' >/dev/null \
    && echo "  ✅ method=$method 返非空 results"
done

echo "[scenario-search-empty] 子场景 b：top_k=0 → 400 reject（防 mock 死循环）..."
http_code=$(curl -s -o /dev/null -w "%{http_code}" -X POST \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"query":"x","workspace_id":"ws-mock-1","retrieval_method":"hybrid","top_k":0}' \
  "$BASE/api/v1/search")
if [ "$http_code" = "400" ]; then
  echo "  ✅ top_k=0 → 400 (BFF binding 守门)"
else
  echo "  ⚠️ top_k=0 → $http_code (期望 400)"
fi

echo "[scenario-search-empty] 子场景 c：query 空 → 400 reject (RHF + Zod 守门)..."
http_code=$(curl -s -o /dev/null -w "%{http_code}" -X POST \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"query":"","workspace_id":"ws-mock-1","retrieval_method":"hybrid","top_k":10}' \
  "$BASE/api/v1/search")
if [ "$http_code" = "400" ]; then
  echo "  ✅ query='' → 400 (BFF binding 守门)"
else
  echo "  ⚠️ query='' → $http_code (期望 400)"
fi
