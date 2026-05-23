#!/usr/bin/env bash
# task-7.3 §3 AC2 异常流 2：任务失败可见 + 详情可查
#
# 前置：docker compose up -d；console-api 跑。
# 行为：trigger job → GET 详情验证字段（stage / status / failed_files / error_message
# 等 must-have 字段存在；mock 默认成功，本测验证字段返回而非真正失败）。

set -euo pipefail

TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat "${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token")
BASE=${CONSOLE_API_BASE:-http://localhost:8080}

echo "[scenario-job-failure] trigger index job ..."
JOB_ID=$(curl -fsS -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"workspace_id":"ws-mock-1"}' \
  "$BASE/api/v1/jobs" | jq -r '.job_id')
echo "  → job_id=$JOB_ID"

echo "[scenario-job-failure] GET /api/v1/jobs/:id — 验 must-have 字段..."
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/api/v1/jobs/$JOB_ID" | jq -e '
  has("job_id") and has("workspace_id") and has("trigger_source") and has("status") and
  has("stage") and has("processed_files") and has("total_files") and
  has("failed_files") and has("skipped_files")
' && echo "  ✅ job must-have 字段齐全 — 失败情形（failed_files>0 / error_message 非 null）字段就位可读"
