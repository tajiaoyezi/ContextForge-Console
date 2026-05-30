# Phase 5: memory-ops

**Status**: Done

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；task-5.1 同步 Ready；§6 端到端 smoke 已填实可执行命令，参 phase-3 §6 同款 `set -euo pipefail` + 127.0.0.1 + stdout grep + BFF-only smoke 方案，UI 完整 E2E 留 v1.x Playwright）。Open Question（Memory 治理数据策略）按 D5 secure-by-default 默认值收口：v1.0 仅 soft delete（30 天 TTL recoverable）；hard delete 留 v1.x（需 env `CONSOLE_API_MEMORY_HARD_DELETE_ENABLED=true` 显式开启 + 再次 ConfirmMiddleware）。
> Done Gate 通过日期：2026-05-23（task-5.1 PR #47 merged + 本 chore PR 跑 §6 端到端 smoke 全过 + AC-P5-1..6 全勾 + reviewer m-1 + 5 nit 一并修；Phase 5 收尾，Phase 6 / 7 仍 Draft）。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 5)
**Depends on**: Phase 2
**Parallel**: 是（可与 Phase 3 / 4 / 6 并行）

## 1. 阶段目标

MemoryOps 记忆治理闭环：按 agent scope 浏览 memory item，可 inspect memory source、可 pin / deprecate / soft delete memory，soft delete / deprecate 操作必须二次确认，memory operation record 持久化并带 `schema_version`。

## 2. 业务价值

兑现次要指标"核心用户完成 ≥ 1 种 memory 治理操作（inspect / soft delete / pin / deprecate）"。覆盖 PRD §Users & Context 场景 4（记忆污染治理）——发现 agent 因过期/污染 memory 持续答错时，pin 正确项并 deprecate 污染项，是 Agent 答错根因下钻链路的治理出口。

## 3. 涉及模块

- `console-web/features/memory`：agent scope filter、memory 列表/详情/operation history 3 页面 + 共享组件 (MemoryScopeFilter / MemoryListItem / MemorySourcePreview / OperationHistoryList) + lib/api/memory.ts + lib/api/memory-ops.ts（复用 task-3.2 已建 `_fetch.ts` + `ConfirmDialog`）
- `console-api/internal/memory`：MemoryOps 治理代理（agent scope 浏览 / inspect / soft delete / pin / deprecate + 破坏性操作二次确认 + memory operation record 持久化 `schema_version`）
- `console-api/internal/store/memory_ops.go`：`MemoryOpsStore` interface + `InMemoryMemoryOpsStore` impl（v1.0 fallback 同 task-3.1 JobsStore 模式；migration `0003_memory_ops.up.sql` ready；切 pgx 留 v1.x issue 跟）
- **上游 prereq**：`console-api/internal/coreadapter` Contract v1 adapter v3 增量（4 新方法 GetMemory / PinMemory / DeprecateMemory / SoftDeleteMemory；ListMemory 已存在）+ MemoryItem.MemoryOperation contractv1 type — task-5.1 实施前主 agent 先派 chore PR 加 adapter v3（同 task-3.1 时 task-1.2 v2 PR #28 模式；亦可与 task-5.1 实施 合并入同一 PR 由 worker 一并做）

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 5.1 | memory | `../tasks/task-5.1-memory.md` |
| 5.2 | pg-memory-ops | `../tasks/task-5.2-pg-memory-ops.md` |

## 5. 依赖关系

- **Depends on**: Phase 2（需安全收敛——memory preview 受 preview 开关与 redaction 约束、soft delete/deprecate 走破坏性操作二次确认框架；need SSE/health）
- **Parallel**: 是——可与 Phase 3 / 4 / 6 并行；均仅依赖 Phase 2，功能域不重叠，经统一 `coreadapter` Contract v1 隔离

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ task-5.1 merge 前主 agent 在主 repo 内手动跑全过；任一步失败 → BLOCK，不 merge。`s2v_preflight_phase` 通过条件 = §6 不含 `<TBD>` + Status ∈ {Ready, In Progress, Done}。

**阶段级验收清单**（每项 unchecked = phase 未收尾；对应 PRD §Implementation Phases · Phase 5 验收标准）：

- [x] **AC-P5-1** UI 可按 agent scope 浏览 memory item（task-5.1 / `GET /api/v1/memory?agent_id=...&scope=...` 200 + MemoryItem must-have 字段齐 + console-web 路由 `/memory` build 通过）
- [x] **AC-P5-2** UI 可 inspect memory source（task-5.1 / `GET /api/v1/memory/:id` 返 source_type + source_ref must-have 字段 + content_preview 受 preview 开关约束）
- [x] **AC-P5-3** 可 pin / deprecate / soft delete memory（task-5.1 / `POST /api/v1/memory/:id/pin` 200 + `POST :id/deprecate` 双因子 412/200 + `POST :id/soft-delete` 双因子 412/200）
- [x] **AC-P5-4** soft delete / deprecate 操作必须二次确认（task-5.1 / `POST :id/deprecate` 缺 `X-Confirm` → 412；含双因子 → 200；soft-delete 同款；pin **不**挂 ConfirmMiddleware — pin 非破坏性操作）
- [x] **AC-P5-5** memory operation record 持久化并带 `schema_version`（task-5.1 / store schema `memory_ops` 表含 `schema_version` 列 + `GET /api/v1/memory-ops/history` 返条目含 `schema_version="v1"`）
- [x] **AC-P5-6** memory content preview 继承 Core redaction + 受 preview 开关约束（task-5.1 / `CONSOLE_API_PREVIEW=false` 默认清空 content_preview 字段 — 复用 task-2.1 preview middleware 全链路）

**端到端 smoke 可执行命令**（按序跑，set -euo pipefail，任一失败即 BLOCK；与 phase-2/3 §6 同款 `127.0.0.1` + stdout grep 方案）：

```bash
set -euo pipefail

# Step 1: 全 phase 单测绿 — 覆盖 task-5.1 全部 deliverable（AC-P5-1..6 单测部分）
bash tools/s2v-unit-test.sh

# Step 2: console-api server 起 + memory BFF endpoint smoke
# ⚠️ 用 127.0.0.1 而非 localhost（phase-1/2/3 §6 同款理由：Windows + SOCKS 代理环境下绕代理）
( cd console-api && CONSOLE_API_PREVIEW=false go run ./cmd/console-api 2>&1 | tee /tmp/console-api.log & )
CONSOLE_API_PID=$!
trap 'kill $CONSOLE_API_PID 2>/dev/null || true' EXIT INT TERM
sleep 5

TOKEN_PATH="${XDG_CONFIG_HOME:-$HOME/.config}/contextforge-console/token"
[ -f "$TOKEN_PATH" ] || TOKEN_PATH="$HOME/.contextforge-console/token"
[ -f "$TOKEN_PATH" ] || { echo "BLOCKED: token 文件不存在 $TOKEN_PATH"; exit 1; }
TOKEN=$(cat "$TOKEN_PATH")
AUTH="Authorization: Bearer $TOKEN"

# AC-P5-1: 按 scope 列 memory
MEM_LIST=$(curl -fsS -H "$AUTH" "http://127.0.0.1:8080/api/v1/memory?agent_id=agent-mock&scope=session")
echo "$MEM_LIST" | grep -qE '"memory_id":"' \
  || { echo "BLOCKED AC-P5-1: GET /memory 响应缺 memory_id"; exit 1; }
MEM_ID=$(echo "$MEM_LIST" | sed -nE 's/.*"memory_id":"([^"]+)".*/\1/p' | head -1)

# AC-P5-2: inspect memory source
MEM_DETAIL=$(curl -fsS -H "$AUTH" "http://127.0.0.1:8080/api/v1/memory/$MEM_ID")
echo "$MEM_DETAIL" | grep -qE '"source_type":"' \
  || { echo "BLOCKED AC-P5-2: GET /memory/:id 响应缺 source_type"; exit 1; }
echo "$MEM_DETAIL" | grep -qE '"source_ref":"' \
  || { echo "BLOCKED AC-P5-2: GET /memory/:id 响应缺 source_ref"; exit 1; }

# AC-P5-6: preview filter（CONSOLE_API_PREVIEW=false 启动 → content_preview 应清空）
echo "$MEM_DETAIL" | grep -qE '"content_preview":""' \
  || { echo "BLOCKED AC-P5-6: CONSOLE_API_PREVIEW=false 时 content_preview 应清空"; exit 1; }

# AC-P5-3 + AC-P5-4: pin（非破坏性，无双因子）
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "$AUTH" "http://127.0.0.1:8080/api/v1/memory/$MEM_ID/pin")
[ "$HTTP_CODE" = "200" ] || { echo "BLOCKED AC-P5-3 pin: 应返 200，实际 $HTTP_CODE"; exit 1; }

# AC-P5-4: deprecate 缺 X-Confirm → 412
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "$AUTH" "http://127.0.0.1:8080/api/v1/memory/$MEM_ID/deprecate")
[ "$HTTP_CODE" = "412" ] || { echo "BLOCKED AC-P5-4 deprecate 缺双因子: 应 412 实际 $HTTP_CODE"; exit 1; }

# AC-P5-4 + AC-P5-3: deprecate 带双因子 → 200
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "$AUTH" -H "X-Confirm: yes" \
  "http://127.0.0.1:8080/api/v1/memory/$MEM_ID/deprecate?confirm=true")
[ "$HTTP_CODE" = "200" ] || { echo "BLOCKED AC-P5-4 deprecate 含双因子: 应 200 实际 $HTTP_CODE"; exit 1; }

# AC-P5-4: soft-delete 缺 X-Confirm → 412
# 用另一个 mem_id（deprecate 后 mem_id 可能不可 soft-delete）
MEM_ID_2=$(echo "$MEM_LIST" | sed -nE 's/.*"memory_id":"([^"]+)".*/\1/p' | sed -n '2p')
[ -n "$MEM_ID_2" ] || MEM_ID_2="$MEM_ID"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "$AUTH" "http://127.0.0.1:8080/api/v1/memory/$MEM_ID_2/soft-delete")
[ "$HTTP_CODE" = "412" ] || { echo "BLOCKED AC-P5-4 soft-delete 缺双因子: 应 412 实际 $HTTP_CODE"; exit 1; }

HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST -H "$AUTH" -H "X-Confirm: yes" \
  "http://127.0.0.1:8080/api/v1/memory/$MEM_ID_2/soft-delete?confirm=true")
[ "$HTTP_CODE" = "200" ] || { echo "BLOCKED AC-P5-4 soft-delete 含双因子: 应 200 实际 $HTTP_CODE"; exit 1; }

# AC-P5-5: operation history 含 schema_version
HISTORY=$(curl -fsS -H "$AUTH" "http://127.0.0.1:8080/api/v1/memory-ops/history?limit=10")
echo "$HISTORY" | grep -qE '"schema_version":"v1"' \
  || { echo "BLOCKED AC-P5-5: history 缺 schema_version=v1"; exit 1; }

kill $CONSOLE_API_PID 2>/dev/null || true
trap - EXIT INT TERM

# Step 3: console-web build 通过（含 /memory 路由）
( cd console-web && pnpm install --frozen-lockfile && pnpm build ) \
  || { echo "BLOCKED: console-web build 失败"; exit 1; }
( cd console-web && pnpm build 2>&1 ) | grep -qE '/memory' \
  || { echo "BLOCKED: console-web build 输出缺 /memory 路由"; exit 1; }

echo "✅ Phase 5 端到端 smoke 全过"
```

> **说明**：
> - AC-P5-6 preview 过滤由 task-2.1 preview middleware 全链路覆盖（含 memory.content_preview）；spec smoke 验"全启动开关 OFF → 字段清空" e2e，task-5.1 单测层补 mock adapter 返非空字符串 + preview middleware 拦截清空的子用例
> - **前端 UI 完整 E2E**（Playwright 模拟 scope 选择 / inspect / pin 按钮 / deprecate 二次确认 dialog）后置 v1.x — v1.0 BFF endpoint + Vitest component test + `next build` 通过已覆盖 PRD Phase 5 验收的"UI 可…"语义；同 phase-3 §6 说明同款理由（R7 新依赖门槛 vs 单元覆盖已足）
> - hard delete 端点（`POST /memory/:id/hard-delete`）在 v1.0 spec 内**不**实现；env `CONSOLE_API_MEMORY_HARD_DELETE_ENABLED` flag 在 task-5.1 §3 Out-of-Scope 段落明示留 v1.x；smoke 不验
> - **Operation record 持久化** = AC-P5-5 schema_version 兼任未来 schema 迁移演进（D3 ADR 同款 schema_version 字段约定）的埋点准备验收

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R3**（敏感数据泄露面，概率中·影响高）：memory content preview 含敏感信息——须继承 Core redaction、preview 默认可关、只读模式（复用 Phase 2 安全收敛）。
- **R1 / R4**（Contract 漂移 / Mock 与真实 Adapter 漂移）：memory 操作经 Contract v1，Mock 须贴 `MemoryItem` must-have 字段（`memory_id / agent_scope / content_preview / source_type / source_ref / status / hit_count / created_at / updated_at`）。
- **Open Question（Memory 治理数据策略）已收口**：v1.0 默认仅 soft delete（30 天 TTL recoverable，超期 Core 自行 hard delete）；hard delete 留 v1.x 需 env `CONSOLE_API_MEMORY_HARD_DELETE_ENABLED=true` 显式开启 + 再次 ConfirmMiddleware（D5 secure-by-default 默认值）。

## 8. Phase Definition of Done

- [x] 本 phase 所有 task spec Status = Done（或按 §12.3 规范 Waived）
- [x] §6 阶段级 AC + 端到端 smoke 已由用户填实且全过（`s2v_preflight_phase` 通过）
- [x] 涉及模块 §9 Verification 全绿（unit-test 强制）
- [x] soft delete / deprecate 均经破坏性操作二次确认；memory operation record 带 `schema_version` 落库
- [x] memory preview 继承 redaction 且受 preview 开关约束（符合 Phase 2 安全收敛 + R3）
- [x] feature 模块只经 `coreadapter` 调 Core（符合 D1）
- [x] PR 已按 team R6 PR-only 合入主干
