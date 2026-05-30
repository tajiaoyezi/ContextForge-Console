# Phase 1: foundation

**Status**: Done

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> Ready Gate 通过日期：2026-05-22（首 phase 无前置；§6 端到端 smoke 当时填实可执行命令，参 phase-2 §6 同款 set -euo pipefail + 跨平台 stdout grep 方案）。
> Done Gate 通过日期：2026-05-22（5 task 全 Done + §6 端到端 smoke 全 3 步过：unit-test 绿 + /healthz 200 + /openapi.json 3.0.3 + console-web pnpm build 8 routes。本 chore PR `chore/phase-1-checklist-backfill` 2026-05-23 补勾 §6 + §8 checkbox 纸面审计痕迹与实质同步 — 早期 phase 收尾尚未建立"checkbox 全勾"规范，由 Phase 2/3/5 chore PR 形成规范后回溯补齐）。解锁 Phase 2 platform-baseline。
> Follow-up：issue #14 (DEFER-1 migration.Version 修复) 已在 task-3.1 实施时验证关闭。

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
| 1.6 | migration-init-fix | `../tasks/task-1.6-migration-init-fix.md` |

> task-1.6 是 phase 收尾后追加的 **v1.x 修复**：task-3.4（issue #41）首次对真 PG 全量 migrate 暴露预存 bug —— 0001_init 占位表 `eval_runs` 与 0004 同名致 collision。删 0001 死占位表（index_jobs/memory_operations/eval_runs）+ 回退 task-3.4 的 UpTo workaround + 收口 task-1.4 TEST-1.4.4。phase Status 维持 Done，task-1.6 独立 Ready→Done 推进。

## 5. 依赖关系

- **Depends on**: 无（首 phase）
- **Parallel**: 否——基础设施 phase，必须先于 Phase 2 完成；Phase 2-7 全部依赖本 phase 产物（Contract v1 接口 / Mock Adapter / api·web 骨架 / store / 聚合脚本）

## 6. 阶段级验收标准 + 端到端 Smoke

> ⚠️ task-1.4 store merge 前主 agent 在主 repo 内手动跑全过；任一步失败 → BLOCK，不 merge。`s2v_preflight_phase` 通过条件 = §6 不含 `<TBD>` + Status ∈ {Ready, In Progress, Done}。

**阶段级验收清单**（每项 unchecked = phase 未收尾；对应 PRD §Implementation Phases · Phase 1 验收标准）：

- [x] **AC-P1-1** console-web 能打开基础布局（task-1.5 / `pnpm build` 通过 + sidebar/header/8 路由占位渲染）
- [x] **AC-P1-2** console-api `/healthz` 可访问（task-1.3 / `curl` 返回 200）
- [x] **AC-P1-3** Mock Adapter 可返回 workspace/search/memory/eval 假数据（task-1.2 / Mock test PASS）
- [x] **AC-P1-4** OpenAPI 文档可生成（task-1.3 / `/openapi.json` 含 `"openapi": "3.x"`）
- [x] **AC-P1-5** Postgres migration 可执行（task-1.4 / `migration.Up/Down/Version` 单测 PASS）
- [x] **AC-P1-6** Redis 连接可用（task-1.4 / `redis.Ping` 单测 PASS）
- [x] **AC-P1-7** Contract v1 must-have 字段清单完成首版（task-1.2 / `coreadapter/contractv1` 12 对象 schema）

**端到端 smoke 可执行命令**（按序跑，set -euo pipefail，任一失败即 BLOCK）：

```bash
set -euo pipefail

# Step 1: 全 phase 单测绿 — 覆盖 task-1.1/1.2/1.3/1.4/1.5 全部 deliverable（AC-P1-3/5/6/7 单测部分）
bash tools/s2v-unit-test.sh

# Step 2: console-api server 起得起来 + /healthz + /openapi.json（AC-P1-2 + AC-P1-4）
# ⚠️ 用 127.0.0.1 而非 localhost — Windows + 系统 SOCKS 代理（如 all_proxy=socks5://127.0.0.1:7897）
# 环境下 curl localhost 会经代理找不到本机 server (Empty reply from server)；IP 字面量绕过代理。
# task-1.4 PR #12 Gate 3 phase smoke 实战发现，已在 issue tracker 留痕。
( cd console-api && go run ./cmd/console-api & )
CONSOLE_API_PID=$!
trap 'kill $CONSOLE_API_PID 2>/dev/null || true' EXIT INT TERM
sleep 5
curl -fsS http://127.0.0.1:8080/healthz | grep -E '"(ok|healthy|status)"'
curl -fsS http://127.0.0.1:8080/openapi.json | grep -E '"openapi":[[:space:]]*"3\.'
kill $CONSOLE_API_PID 2>/dev/null || true
trap - EXIT INT TERM

# Step 3: console-web 生产 build 通过（AC-P1-1）
( cd console-web && pnpm build )

echo "✅ Phase 1 端到端 smoke 全过"
```

> **说明**：
> - Postgres / Redis 真实服务启动留给 worker 在单测内用 miniredis + dockertest（task-1.4 §5.2）封装，Step 1 即覆盖 AC-P1-5/6 — 不再单独起服务
> - Step 2 假定 console-api 默认监听 `:8080`（task-1.3 §5.3 NewRouter 行为）；端口冲突时由操作者 `PORT=8081 ...` 注入
> - Step 3 用 `pnpm build` 而非 `pnpm dev` — 生产 build 通过即证明骨架 + import 路径 + tsconfig 等全部正确（dev server 起动慢且需端口）

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R1**（Contract v1 未冻结/漂移，概率高·影响高）：本 phase 首版 Contract v1 + Mock Adapter 即"契约金标准"，须显式版本化、契约测试守门。
- **R4**（Mock 与真实 Adapter 行为漂移，概率中·影响中）：Mock 须严格贴 Contract v1 must-have 字段 schema，为 Phase 7 conformance test 留接口。
- **本 phase 特有**：`tools/` 聚合脚本若未正确实现"目录不存在跳过/存在则失败非零"语义 → 后续 phase 基线绿误判（greenfield 识别错误）。

## 8. Phase Definition of Done

- [x] 本 phase 所有 task spec Status = Done（或按 §12.3 规范 Waived）
- [x] §6 阶段级 AC + 端到端 smoke 已由用户填实且全过（`s2v_preflight_phase` 通过）
- [x] 涉及模块 §9 Verification 全绿（unit-test 强制；`tools/` 聚合脚本可跑）
- [x] Contract v1 must-have 字段清单首版已落库并被 Mock Adapter 单测覆盖
- [x] 关联 ADR（D1/D6/D8）无未决冲突
- [x] PR 已按 team R6 PR-only 合入主干（feature branch 回收）
