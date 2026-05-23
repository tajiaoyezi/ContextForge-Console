#!/usr/bin/env bash
# task-7.3 §3 AC3 边界：redaction & preview 关闭策略演示
#
# 启动 console-api 时 CONSOLE_API_PREVIEW=false 时所有 preview 字段返 ""（D5 fail-closed）。

set -euo pipefail

TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}

# v1.0 secure-by-default：CONSOLE_API_PREVIEW=false 是默认；本脚本验当前 console-api
# 的 PREVIEW 设置下行为
echo "[scenario-redaction] GET /api/v1/memory — 验 content_preview 字段..."
ITEMS=$(curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/memory")
PREVIEW_COUNT=$(echo "$ITEMS" | jq '[.[] | select(.content_preview != "")] | length')
echo "  → 含非空 content_preview 项：$PREVIEW_COUNT 条"
echo "  ℹ️  当前 CONSOLE_API_PREVIEW 状态：$(curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/health/core" | jq -r '.preview // "unknown"')"
echo "  说明：CONSOLE_API_PREVIEW=false 时 PREVIEW_COUNT 应为 0（mock 数据被 redact）"
echo "  说明：CONSOLE_API_PREVIEW=true 时 PREVIEW_COUNT > 0"

echo "[scenario-redaction] POST /api/v1/search — 验 chunk_text_preview 字段..."
SEARCH_RESULTS=$(curl -fsS -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"query":"hello","workspace_id":"ws-mock-1","retrieval_method":"hybrid","top_k":3}' \
  "$BASE/api/v1/search")
CHUNK_PREVIEW_COUNT=$(echo "$SEARCH_RESULTS" | jq '[.[] | select(.chunk_text_preview != "")] | length')
echo "  → 含非空 chunk_text_preview 项：$CHUNK_PREVIEW_COUNT 条 / 共 $(echo $SEARCH_RESULTS | jq 'length') 条"
echo "  说明：CONSOLE_API_PREVIEW=false 时所有 SearchResult.chunk_text_preview='' (D5 fail-closed)"
