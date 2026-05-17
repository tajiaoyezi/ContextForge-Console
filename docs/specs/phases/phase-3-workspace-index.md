# Phase 3: workspace-index

**Status**: Draft

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> ⚠️ §6 含 `<TBD-by-user>`：该 phase 最后一个 task 完工/合并前必须填实（team §4 Gate 3 `s2v_preflight_phase` 强制；C1 集成兜底）。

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

## 5. 依赖关系

- **Depends on**: Phase 2（需安全收敛 + SSE 通道推送任务进度 + Core 健康检查）
- **Parallel**: 是——可与 Phase 4 (search-lab) / Phase 5 (memory-ops) / Phase 6 (eval-reports) 并行；四者均仅依赖 Phase 2，功能域不重叠，经统一 `coreadapter` Contract v1 边界隔离

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ `<TBD-by-user>`：用户在该 phase 最后一个 task 完工/合并前把"端到端 smoke"填实为可执行命令且全过。

**参考（来自 PRD §Implementation Phases > Phase 验收标准 · Phase 3）**：
- UI 可创建/连接本地 workspace
- UI 可触发 index job
- Job 状态支持 queued/running/succeeded/failed/cancelled
- Index job 记录 `trigger_source`
- 可展示 parse/chunk/embed/index 阶段进度
- 可展示失败文件与错误明细
- 支持取消或重试任务

**端到端 smoke（待填实，全过才允许该 phase 收尾）**：
- [ ] `<TBD-by-user：可执行命令——如对 Mock/CLI Adapter 触发 index job → 经 SSE 收到阶段进度 → 注入失败 → UI 显示失败文件 + 重试成功；trigger_source=console 已落库>`

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R5**（任务编排与状态一致性，概率中·影响中）：本 phase 核心风险——以 Core 为权威源 + 定期 reconcile 对账 + 状态带心跳/TTL + UI 显示"最后同步时间"。
- **R1 / R4**（Contract 漂移 / Mock 与真实 Adapter 漂移）：jobs 经 Contract v1 调用，Mock/CLI 行为须贴 must-have 字段（`IndexJob` 字段集见 PRD）。
- **R7**（Core 可视化字段不足）：阶段进度/失败文件依赖 `IndexJob.stage / failed_files / skipped_files / error_message`，缺失须优雅降级 + 标注"Core 未提供"。

## 8. Phase Definition of Done

- [ ] 本 phase 所有 task spec Status = Done（或按 §12.3 规范 Waived）
- [ ] §6 阶段级 AC + 端到端 smoke 已由用户填实且全过（`s2v_preflight_phase` 通过）
- [ ] 涉及模块 §9 Verification 全绿（unit-test 强制）
- [ ] `IndexJob.trigger_source` 埋点已落库且可统计 Console 触发占比
- [ ] feature 模块只经 `coreadapter` 调 Core（无绕过 adapter 直连，符合 D1）
- [ ] PR 已按 team R6 PR-only 合入主干
