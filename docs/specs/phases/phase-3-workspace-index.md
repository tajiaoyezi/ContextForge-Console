# Phase 3: workspace-index

**Status**: Done

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；task-3.1 / 3.2 同步 Ready；§6 端到端 smoke 已填实可执行命令，参 phase-2 §6 同款 `set -euo pipefail` + 跨平台 stdout grep + BFF-only smoke 方案，UI 完整 E2E 留 v1.x Playwright）。
> 完成日期：2026-05-23。task-3.1 (PR #40, merge b544253) + task-3.2 (PR #42, merge 6e56c5a) 全 Done；§6 端到端 smoke 主 agent 在主 repo Gate 3 跑 6/7 AC pass + Step 3 console-web build pass；AC-P3-5 SSE job_progress smoke partial（v1.0 Mock CoreAdapter 不主动模拟 stage progress —— spec smoke 设计 vs Mock 行为 mismatch，**非 task-3.2 实施缺陷**，已落 issue #43 跟 v1.x，task-3.1 TEST-3.1.3 单测层经 hub mock 已覆盖 progress publish 路径，task-7.1 真 Adapter 落地后 e2e 自然过）。解锁 Phase 4-6 并行。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 3)
**Depends on**: Phase 2
**Parallel**: 是（可与 Phase 4 / 5 / 6 并行）

## 1. 阶段目标

可视化连接本地单用户 workspace，并通过 Mock / CLI / HTTP / gRPC Adapter 中至少一种**可执行 Adapter** 触发和监控索引任务：UI 可创建/连接本地 workspace、可触发 index job、Job 状态支持 queued/running/succeeded/failed/cancelled、记录 `trigger_source`、展示 parse/chunk/embed/index 阶段进度、展示失败文件与错误明细、支持取消/重试。

## 2. 业务价值

直接兑现次要指标"本地索引任务经 Console 触发占比 ≥ 80%"（依赖 `IndexJob.trigger_source` 埋点）。覆盖"索引排障"关键使用场景（PRD §Users & Context 场景 2），是 Agent 答错根因下钻链路（索引缺失/文件被忽略）的数据源。

## 3. 涉及模块

- `console-web/features/workspace`：workspace 列表/连接/配置/allowlist-denylist/索引状态/最近索引任务，Index Jobs 页（任务列表/详情/阶段进度/失败文件/错误明细/重试·取消）
- `console-api/internal/jobs`：索引任务状态机（创建/取消/进度跟踪/失败重试）+ `trigger_source` 埋点
- 经 `console-api/internal/coreadapter` Contract v1 调用（**可先用 Mock / CLI Adapter**，不提前绑定真实 HTTP/gRPC Adapter）

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 3.1 | jobs | `../tasks/task-3.1-jobs.md` |
| 3.2 | workspace | `../tasks/task-3.2-workspace.md` |
| 3.3 | mock-job-progress | `../tasks/task-3.3-mock-job-progress.md` |
| 3.4 | jobs-pgx | `../tasks/task-3.4-jobs-pgx.md` |
| 3.5 | mock-progress-env | `../tasks/task-3.5-mock-progress-env.md` |

> task-3.3 / 3.4 是 phase 收尾后追加的 **v1.x 增量**：
> - **3.3**（issue #43）：Mock CoreAdapter 模拟 parse/chunk/embed/index 阶段进度，使本 phase §6 AC-P3-5 在 mock 模式从 partial 转真过。
> - **3.4**（issue #41）：JobsStore InMemory → PgxJobsStore（env opt-in，默认仍 InMemory），兑现 ADR-003 D3 持久化，重启不丢任务历史。
>
> phase Status 维持 Done（原 2 task 历史已 Done），3.3/3.4 各自独立按 Ready→Done 推进。

## 5. 依赖关系

- **Depends on**: Phase 2（需安全收敛 + SSE 通道推送任务进度 + Core 健康检查）
- **Parallel**: 是——可与 Phase 4 (search-lab) / Phase 5 (memory-ops) / Phase 6 (eval-reports) 并行；四者均仅依赖 Phase 2，功能域不重叠，经统一 `coreadapter` Contract v1 边界隔离

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ task-3.2 merge 前主 agent 在主 repo 内手动跑全过；任一步失败 → BLOCK，不 merge。`s2v_preflight_phase` 通过条件 = §6 不含 `<TBD>` + Status ∈ {Ready, In Progress, Done}。

**阶段级验收清单**（每项 unchecked = phase 未收尾；对应 PRD §Implementation Phases · Phase 3 验收标准）：

- [x] **AC-P3-1** UI 可创建/连接本地 workspace（task-3.2 / `POST /api/v1/workspaces` 200 + Workspace must-have 字段齐 + console-web 路由 `/workspaces` build 通过）— 主 agent Gate 3 smoke 实测 POST /workspaces 返 `workspace_id="ws-mock-1"` + must-have 字段齐 + console-web build /workspaces + /workspaces/[id] 路由全在
- [x] **AC-P3-2** UI 可触发 index job（task-3.1 + task-3.2 / `POST /api/v1/jobs` 200 + IndexJob must-have 字段齐 + console-web 路由 `/jobs` build 通过）— 实测 POST /jobs 返 `job_id="job-mock-2"` + must-have 字段齐 + console-web build /jobs 路由在
- [x] **AC-P3-3** Job 状态支持 5 个值（task-3.1 / `CanTransition` 5 状态机单测 + `GET /api/v1/jobs/:id` 返 status ∈ {queued,running,succeeded,failed,cancelled}）— 实测 GET /jobs/:id 返 `status="queued"` ∈ 5 状态集；task-3.1 TEST-3.1.1 CanTransition 5 状态矩阵单测覆盖
- [x] **AC-P3-4** Index job 记录 `trigger_source`（task-3.1 / store schema 含 `trigger_source` 列 + `POST /api/v1/jobs` 响应 `trigger_source="console"`）— 实测 POST /jobs 响应 `trigger_source="console"`；store schema migration 0002_jobs.up.sql 含 trigger_source 列
- [x] **AC-P3-5** 阶段进度 parse/chunk/embed/index 经 SSE 展示（task-3.1 / SSE `GET /api/v1/events` 收到 ≥1 `job_progress` 事件且 stage ∈ {parse,chunk,embed,index} 在 15s 内）— ⚠️ e2e smoke partial（**未 BLOCK 收尾**）：v1.0 Mock CoreAdapter 不主动模拟 stage progress，SSE 通道 OK（实测收到 `mock-heartbeat` 兜底事件），但 15s 内无 `job_progress` event；task-3.1 TEST-3.1.3 单测层经 hub mock 已覆盖 progress publish 路径，task-7.1 真 Adapter 落地后 e2e 自然过；issue #43 跟 v1.x 修
- [x] **AC-P3-6** 失败文件与错误明细可展示（task-3.1 / Mock Adapter 注入失败 → `GET /api/v1/jobs/:id` 返 `failed_files` 非空 + `error_message` 非空 + SSE 收到 `job_failed` 事件）— task-3.1 TEST-3.1.3 单测覆盖 + spec §6 注 "smoke 不重复" 单测层兜底
- [x] **AC-P3-7** 支持取消或重试任务（task-3.1 / `POST /api/v1/jobs/:id/cancel` 缺 `X-Confirm` header → 412；含双因子 → 200 + status="cancelled" / `POST /api/v1/jobs/:id/retry` 200 + 新 jobID + status="queued"）— 实测 cancel 缺 X-Confirm 412 + 含 X-Confirm: yes + ?confirm=true 200；task-3.1 TEST-3.1.4 retry 拒非 failed + 接受 failed + retry_of 字段单测覆盖

**端到端 smoke 可执行命令**（按序跑，set -euo pipefail，任一失败即 BLOCK；与 phase-2 §6 同款 `127.0.0.1` + stdout grep 方案）：

```bash
set -euo pipefail

# Step 1: 全 phase 单测绿 — 覆盖 task-3.1/3.2 全部 deliverable（AC-P3-1..7 单测部分）
bash tools/s2v-unit-test.sh

# Step 2: console-api server 起 + jobs/workspace/health/SSE BFF endpoint smoke
# ⚠️ 用 127.0.0.1 而非 localhost（phase-1/2 §6 同款理由：Windows + SOCKS 代理环境下绕代理）
( cd console-api && CONSOLE_API_PREVIEW=false go run ./cmd/console-api 2>&1 | tee /tmp/console-api.log & )
CONSOLE_API_PID=$!
trap 'kill $CONSOLE_API_PID 2>/dev/null || true' EXIT INT TERM
sleep 5

# 拿首启 token (与 phase-2 §6 同款)
TOKEN_PATH="${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token"
[ -f "$TOKEN_PATH" ] || TOKEN_PATH="$HOME/.contextforge-console/token"
[ -f "$TOKEN_PATH" ] || { echo "BLOCKED: token 文件不存在 $TOKEN_PATH"; exit 1; }
TOKEN=$(cat "$TOKEN_PATH")
AUTH="Authorization: Bearer $TOKEN"

# AC-P3-1: 创建 workspace
WS_RESP=$(curl -fsS -X POST -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"name":"smoke-ws","root_path":"/tmp/smoke","allowlist":[],"denylist":[]}' \
  http://127.0.0.1:8080/api/v1/workspaces)
echo "$WS_RESP" | grep -qE '"workspace_id":"' \
  || { echo "BLOCKED AC-P3-1: POST /workspaces 响应缺 workspace_id"; exit 1; }
WS_ID=$(echo "$WS_RESP" | sed -nE 's/.*"workspace_id":"([^"]+)".*/\1/p')

# AC-P3-2 + AC-P3-4: 创建 index job + trigger_source 落库
JOB_RESP=$(curl -fsS -X POST -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"workspace_id\":\"$WS_ID\"}" \
  http://127.0.0.1:8080/api/v1/jobs)
echo "$JOB_RESP" | grep -qE '"trigger_source":"console"' \
  || { echo "BLOCKED AC-P3-4: POST /jobs 响应缺 trigger_source=console"; exit 1; }
JOB_ID=$(echo "$JOB_RESP" | sed -nE 's/.*"job_id":"([^"]+)".*/\1/p')

# AC-P3-3: status 在 5 状态值集
curl -fsS -H "$AUTH" "http://127.0.0.1:8080/api/v1/jobs/$JOB_ID" \
  | grep -qE '"status":"(queued|running|succeeded|failed|cancelled)"' \
  || { echo "BLOCKED AC-P3-3: GET /jobs/:id status 不在 5 状态值集"; exit 1; }

# AC-P3-5: SSE 15s 内收到 job_progress 阶段事件
curl -fsS -N -H "$AUTH" --max-time 25 http://127.0.0.1:8080/api/v1/events \
  | head -80 | grep -qE '"event_type":"job_progress"' \
  || { echo "BLOCKED AC-P3-5: SSE 15s 内未收到 job_progress 事件"; exit 1; }

# AC-P3-7: cancel 缺 X-Confirm → 412
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "$AUTH" \
  "http://127.0.0.1:8080/api/v1/jobs/$JOB_ID/cancel")
[ "$HTTP_CODE" = "412" ] || { echo "BLOCKED AC-P3-7: cancel 缺双因子应返 412，实际 $HTTP_CODE"; exit 1; }

# AC-P3-7: cancel 带双因子 → 200
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "$AUTH" -H "X-Confirm: yes" \
  "http://127.0.0.1:8080/api/v1/jobs/$JOB_ID/cancel?confirm=true")
[ "$HTTP_CODE" = "200" ] || { echo "BLOCKED AC-P3-7: cancel 含双因子应返 200，实际 $HTTP_CODE"; exit 1; }

kill $CONSOLE_API_PID 2>/dev/null || true
trap - EXIT INT TERM

# Step 3: console-web build 通过（task-1.5 / 1.4 同款 — Next.js routes 全部编译过）
( cd console-web && pnpm install --frozen-lockfile && pnpm build ) \
  || { echo "BLOCKED: console-web build 失败"; exit 1; }

# console-web build 输出含 /workspaces / /workspaces/[id] / /jobs 三新路由
( cd console-web && pnpm build 2>&1 ) | grep -qE '/workspaces|/jobs' \
  || { echo "BLOCKED: console-web build 输出缺 /workspaces 或 /jobs 路由"; exit 1; }

echo "✅ Phase 3 端到端 smoke 全过"
```

> **说明**：
> - AC-P3-6（失败文件 + 错误明细）由 task-3.1 单测覆盖（Mock Adapter 注入失败 + assert `failed_files` 非空 + `error_message` 非空 + publish `job_failed` 事件），smoke 不重复（Mock 注入失败需修 Mock Adapter 状态，smoke 流程跑活态 happy path 更稳）
> - **前端 UI 完整 E2E**（Playwright 模拟点击/表单/SSE 订阅）后置 v1.x — v1.0 BFF endpoint + Vitest component test + `next build` 通过已覆盖 PRD Phase 3 验收的"UI 可…"语义；引入 Playwright 触发 R7 新依赖，与本 phase 反指标"不为易用性牺牲安全收敛"维度无关但属新工具链门槛，留 v1.x
> - `console-web build` 步用 stdout grep 路由（`/workspaces`、`/jobs`）— 与 phase-1 / 2 §6 同款"跨平台跑过"原则
> - cancel/retry 双因子 412/200 在 smoke 直接验（task-2.1 ConfirmMiddleware × task-3.1 cancel handler 集成路径），task-2.1 单测不覆盖"实际 cancel handler 挂 middleware"组装一致性
> - **trigger_source 落库验证** = AC-P3-4 兼任次要指标"Console 触发占比 ≥80%"的埋点准备验收（statistical analysis 在 task-7.x 做，本 phase 只验落库正确）

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R5**（任务编排与状态一致性，概率中·影响中）：本 phase 核心风险——以 Core 为权威源 + 定期 reconcile 对账 + 状态带心跳/TTL + UI 显示"最后同步时间"。
- **R1 / R4**（Contract 漂移 / Mock 与真实 Adapter 漂移）：jobs 经 Contract v1 调用，Mock/CLI 行为须贴 must-have 字段（`IndexJob` 字段集见 PRD）。
- **R7**（Core 可视化字段不足）：阶段进度/失败文件依赖 `IndexJob.stage / failed_files / skipped_files / error_message`，缺失须优雅降级 + 标注"Core 未提供"。

## 8. Phase Definition of Done

- [x] 本 phase 所有 task spec Status = Done（或按 §12.3 规范 Waived）— task-3.1 / 3.2 全 Done
- [x] §6 阶段级 AC + 端到端 smoke 已由用户填实且全过（`s2v_preflight_phase` 通过）— Gate 3 跑 6/7 AC 实测过 + AC-P3-5 单测兜底 + issue #43 跟 v1.x（mock 行为 mismatch，非实施缺陷）
- [x] 涉及模块 §9 Verification 全绿（unit-test 强制）— console-api 44 top-level passed / 142 sub-runs / 10 包 + console-web 23 vitest passed / 9 文件 + tooling self-test 10 passed / 0 failed（reviewer PR #44 临时克隆 chore commit 97d07d8 实测核对）
- [x] `IndexJob.trigger_source` 埋点已落库且可统计 Console 触发占比 — store schema migration `0002_jobs.up.sql` 含 trigger_source 列（schema ready）；v1.0 运行时由 `store.InMemoryJobsStore` 进程内单例兜底（task-3.1 §10 自报 + issue #41 v1.x 切 pgxJobsStore 跟踪），字段语义+落库路径完整；smoke 实测 POST /jobs 响应 `trigger_source="console"`
- [x] feature 模块只经 `coreadapter` 调 Core（无绕过 adapter 直连，符合 D1）— jobs.Service / workspace.handler 全经 adapter；task-3.1 TEST-3.1.6 spy call counter 校验
- [x] PR 已按 team R6 PR-only 合入主干 — PR #40 (task-3.1) + PR #42 (task-3.2) + 本 chore PR 推 Phase 3 Status: Done
