# Phase 5: memory-ops

**Status**: Draft

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> ⚠️ §6 含 `<TBD-by-user>`：该 phase 最后一个 task 完工/合并前必须填实（team §4 Gate 3 `s2v_preflight_phase` 强制；C1 集成兜底）。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 5)
**Depends on**: Phase 2
**Parallel**: 是（可与 Phase 3 / 4 / 6 并行）

## 1. 阶段目标

MemoryOps 记忆治理闭环：按 agent scope 浏览 memory item，可 inspect memory source、可 pin / deprecate / soft delete memory，soft delete / deprecate 操作必须二次确认，memory operation record 持久化并带 `schema_version`。

## 2. 业务价值

兑现次要指标"核心用户完成 ≥ 1 种 memory 治理操作（inspect / soft delete / pin / deprecate）"。覆盖 PRD §Users & Context 场景 4（记忆污染治理）——发现 agent 因过期/污染 memory 持续答错时，pin 正确项并 deprecate 污染项，是 Agent 答错根因下钻链路的治理出口。

## 3. 涉及模块

- `console-web/features/memory`：agent scope、memory 列表、inspect、pin、deprecate、soft delete、operation history
- `console-api/internal/memory`：MemoryOps 治理代理（agent scope 浏览 / inspect / soft delete / pin / deprecate + 破坏性操作二次确认 + memory operation record 持久化 `schema_version`）
- 经 `console-api/internal/coreadapter` Contract v1 调用（**可先用 Mock / CLI Adapter**）

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 5.1 | memory | `../tasks/task-5.1-memory.md` |

## 5. 依赖关系

- **Depends on**: Phase 2（需安全收敛——memory preview 受 preview 开关与 redaction 约束、soft delete/deprecate 走破坏性操作二次确认框架；need SSE/health）
- **Parallel**: 是——可与 Phase 3 / 4 / 6 并行；均仅依赖 Phase 2，功能域不重叠，经统一 `coreadapter` Contract v1 隔离

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ `<TBD-by-user>`：用户在该 phase 最后一个 task 完工/合并前把"端到端 smoke"填实为可执行命令且全过。

**参考（来自 PRD §Implementation Phases > Phase 验收标准 · Phase 5）**：
- 可按 agent scope 浏览 memory item
- 可 inspect memory source
- 可 pin / deprecate / soft delete memory
- soft delete / deprecate 操作必须二次确认
- memory operation record 持久化并带 `schema_version`

**端到端 smoke（待填实，全过才允许该 phase 收尾）**：
- [ ] `<TBD-by-user：可执行命令——如对 Mock Adapter 按 scope 列 memory → inspect source → soft delete 触发二次确认 → operation record 落库带 schema_version → operation history 可见>`

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R3**（敏感数据泄露面，概率中·影响高）：memory content preview 含敏感信息——须继承 Core redaction、preview 默认可关、只读模式（复用 Phase 2 安全收敛）。
- **R1 / R4**（Contract 漂移 / Mock 与真实 Adapter 漂移）：memory 操作经 Contract v1，Mock 须贴 `MemoryItem` must-have 字段（`memory_id / agent_scope / content_preview / source_ref / status / hit_count` 等）。
- **关联 Open Question**（Memory 治理数据策略）：soft delete 是否可恢复、hard delete 是否允许开启 — 须与 Core owner / 安全相关方确认后方可在 §6 收口；本 phase 默认仅 soft delete。

## 8. Phase Definition of Done

- [ ] 本 phase 所有 task spec Status = Done（或按 §12.3 规范 Waived）
- [ ] §6 阶段级 AC + 端到端 smoke 已由用户填实且全过（`s2v_preflight_phase` 通过）
- [ ] 涉及模块 §9 Verification 全绿（unit-test 强制）
- [ ] soft delete / deprecate 均经破坏性操作二次确认；memory operation record 带 `schema_version` 落库
- [ ] memory preview 继承 redaction 且受 preview 开关约束（符合 Phase 2 安全收敛 + R3）
- [ ] feature 模块只经 `coreadapter` 调 Core（符合 D1）
- [ ] PR 已按 team R6 PR-only 合入主干
