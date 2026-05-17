# Phase 1: foundation

**Status**: Draft

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> ⚠️ 本 phase spec §6（阶段级 AC + 端到端 smoke）当前含 `<TBD-by-user>`：该 phase **最后一个 task 完工/合并前**必须填实（team §4 Gate 3 `s2v_preflight_phase` 强制；§6 仍 `<TBD>`/空 → BLOCK，C1 集成兜底）。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 1)
**Depends on**: -（无前置，基础设施）
**Parallel**: 否（基础设施；阻塞 Phase 2-7）

## 1. 阶段目标

`console-web ↔ console-api ↔ Mock Core` 端到端空链路跑通，得到一个可运行的 Console 外壳：前端能打开基础布局、后端 `/healthz` 可访问、Mock Adapter 可返回 workspace/search/memory/eval 假数据、OpenAPI 文档可生成、Postgres migration 可执行、Redis 连接可用、Core Integration Contract v1 must-have 字段清单完成首版。

## 2. 业务价值

解锁后续所有 phase 的可运行地基。Mock Adapter 是 D6 决策（Mock 作 Core 替身）与反指标"不绑死 Core 内部实现"的落地前提——它让 Phase 3/4/5/6 能在**无真实 Core** 时并行开发与回归（支撑 PRD 并发拓扑与 Search Lab 主指标 <3min 的前置条件）。`tools/` 聚合脚本在此 phase 建立，是后续所有 `/s2v-implement` 基线绿与 §9 Verification 的运行基础。

## 3. 涉及模块

- `console-api/`：Gin + OpenAPI BFF 骨架（`/healthz`、OpenAPI 文档生成）；`go.mod` 位于此目录
- `console-api/internal/coreadapter`：Core Integration Contract v1 接口定义 + **Mock Adapter**（Console↔Core 唯一边界）
- `console-api/internal/store`：PostgreSQL migration 框架 + Redis 接入
- `console-web/`：Next.js 路由/布局骨架（pnpm 管理）
- `tools/`：`s2v-install.sh` / `s2v-typecheck.sh` / `s2v-unit-test.sh` 三个聚合脚本（语义见 `docs/s2v-adapter.md` §Commands 注释；目录不存在跳过、存在则失败非零）
- Contract v1 must-have 字段清单首版（依据 PRD §Technical Approach「Contract v1 must-have 字段」）

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`（IDE 可点击跳转）。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 1.1 | tooling | `../tasks/task-1.1-tooling.md` |
| 1.2 | coreadapter | `../tasks/task-1.2-coreadapter.md` |
| 1.3 | console-api | `../tasks/task-1.3-console-api.md` |
| 1.4 | store | `../tasks/task-1.4-store.md` |
| 1.5 | console-web | `../tasks/task-1.5-console-web.md` |

## 5. 依赖关系

- **Depends on**: 无（首 phase）
- **Parallel**: 否——基础设施 phase，必须先于 Phase 2 完成；Phase 2-7 全部依赖本 phase 产物（Contract v1 接口 / Mock Adapter / api·web 骨架 / store / 聚合脚本）

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ `<TBD-by-user>`：init 时无法确定可执行的端到端 smoke 命令。下方"参考"来自 PRD，用户在该 phase 最后一个 task 完工/合并前必须把"端到端 smoke"填实为可执行命令且全过（`s2v_preflight_phase` 强制）。

**参考（来自 PRD §Implementation Phases > Phase 验收标准 · Phase 1）**：
- `console-web` 能打开基础布局
- `console-api /healthz` 可访问
- Mock Adapter 可返回 workspace/search/memory/eval 假数据
- OpenAPI 文档可生成
- Postgres migration 可执行
- Redis 连接可用
- Contract v1 must-have 字段清单完成首版

**端到端 smoke（待填实，全过才允许该 phase 收尾）**：
- [ ] `<TBD-by-user：可执行命令——如 bash tools/s2v-unit-test.sh 全绿 + curl localhost:<port>/healthz 返回 200 + Mock Adapter 单测覆盖 must-have 字段>`

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R1**（Contract v1 未冻结/漂移，概率高·影响高）：本 phase 首版 Contract v1 + Mock Adapter 即"契约金标准"，须显式版本化、契约测试守门。
- **R4**（Mock 与真实 Adapter 行为漂移，概率中·影响中）：Mock 须严格贴 Contract v1 must-have 字段 schema，为 Phase 7 conformance test 留接口。
- **本 phase 特有**：`tools/` 聚合脚本若未正确实现"目录不存在跳过/存在则失败非零"语义 → 后续 phase 基线绿误判（greenfield 识别错误）。

## 8. Phase Definition of Done

- [ ] 本 phase 所有 task spec Status = Done（或按 §12.3 规范 Waived）
- [ ] §6 阶段级 AC + 端到端 smoke 已由用户填实且全过（`s2v_preflight_phase` 通过）
- [ ] 涉及模块 §9 Verification 全绿（unit-test 强制；`tools/` 聚合脚本可跑）
- [ ] Contract v1 must-have 字段清单首版已落库并被 Mock Adapter 单测覆盖
- [ ] 关联 ADR（D1/D6/D8）无未决冲突
- [ ] PR 已按 team R6 PR-only 合入主干（feature branch 回收）
