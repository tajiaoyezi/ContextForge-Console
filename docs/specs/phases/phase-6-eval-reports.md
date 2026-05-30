# Phase 6: eval-reports

**Status**: Done

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> ⚠️ §6 含 `<TBD-by-user>`：该 phase 最后一个 task 完工/合并前必须填实（team §4 Gate 3 `s2v_preflight_phase` 强制；C1 集成兜底）。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 6)
**Depends on**: Phase 2
**Parallel**: 是（可与 Phase 3 / 4 / 5 并行）

## 1. 阶段目标

触发 eval、持久化、默认保留并对比最近 5 次 run：可触发 eval run、可持久化 eval run metadata 和 case result、可展示 recall@k / precision 或 Core Eval 定义的指标、默认可保留并对比最近 5 次 run、可展示用例级 diff 和失败 query。

## 2. 业务价值

兑现次要指标"可保留、打开并对比最近 ≥ 5 次 eval run，且能查看指标变化和用例级 diff"。覆盖 PRD §Users & Context 场景 5（Eval 回归对比）——调参后跑 eval，与最近 5 次 run 并排看指标升降与回归用例，是检索质量迭代的量化闭环。

## 3. 涉及模块

- `console-web/features/eval`：eval run 列表、默认最近 5 次对比、指标变化、case-level diff、失败 query、回归用例
- `console-api/internal/eval`：eval run 触发 / 持久化（带 `schema_version`）/ 指标 + 用例级 diff 对比（默认保留最近 5 次，N 可配置）
- 经 `console-api/internal/coreadapter` Contract v1 调用（**可先用 Mock / CLI Adapter**）

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 6.1 | eval | `../tasks/task-6.1-eval.md` |
| 6.2 | pg-eval-runs | `../tasks/task-6.2-pg-eval-runs.md` |

## 5. 依赖关系

- **Depends on**: Phase 2（需安全收敛 + SSE 推送 eval run 进度 + Core 健康检查）
- **Parallel**: 是——可与 Phase 3 / 4 / 5 并行；均仅依赖 Phase 2，功能域不重叠，经统一 `coreadapter` Contract v1 隔离

## 6. 阶段级验收标准 + 端到端 Smoke

> ✅ 2026-05-23 由 chore/draft-spec-batch PR #51 填实，task-6.1 worker 完工时跑过本节命令清单是 phase-6 Done 前置（`s2v_preflight_phase` C1 集成兜底）。

**参考（来自 PRD §Implementation Phases > Phase 验收标准 · Phase 6）**：
- 可触发 eval run
- 可持久化 eval run metadata 和 case result
- 可展示 recall@k / precision 或 Core Eval 定义的指标
- 默认可保留并对比最近 5 次 run
- 可展示用例级 diff 和失败 query

**端到端 smoke（全过才允许该 phase 收尾）**：

```bash
TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat $XDG_CONFIG_HOME/contextforge-console/token)
URL=http://127.0.0.1:8080/api/v1

# AC1 触发 eval run + AC2 持久化 metadata 带 schema_version + AC3 metrics 字段（task-6.1 兑现）
# 1) POST /eval-runs 触发 2 次（Mock Adapter 返不同 metrics 模拟调参对比）
RUN1=$(curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"workspace_id":"ws-mock-1","config_snapshot":{"retrieval":"vector","top_k":10}}' \
  $URL/eval-runs | jq -r '.eval_run_id')
RUN2=$(curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"workspace_id":"ws-mock-1","config_snapshot":{"retrieval":"hybrid","top_k":10}}' \
  $URL/eval-runs | jq -r '.eval_run_id')

# 2) 等 Mock progress poll 完成（5s + 兜底） + 验证 GET /eval-runs/:id 带 schema_version="v1" + metrics + case_results
sleep 8
curl -fsS -H "Authorization: Bearer $TOKEN" $URL/eval-runs/$RUN1 | jq -e '.schema_version == "v1" and (.metrics | length > 0) and (.case_results | length > 0)'
curl -fsS -H "Authorization: Bearer $TOKEN" $URL/eval-runs/$RUN2 | jq -e '.schema_version == "v1" and (.metrics | length > 0)'

# AC4 默认最近 5 + N 可配
# 3) GET /eval-runs?n=5 返按 started_at desc 最近 5 runs（本次 2 + Mock 兜底历史填到 ≥2）
curl -fsS -H "Authorization: Bearer $TOKEN" "$URL/eval-runs?n=5" | jq -e 'length >= 2 and length <= 5'

# AC5 用例级 diff + 失败 query 列
# 4) GET /eval-runs/compare?run_ids=RUN1,RUN2 返 Comparison 含 metric_changes / regressions / fixes / stable_count
curl -fsS -H "Authorization: Bearer $TOKEN" "$URL/eval-runs/compare?run_ids=$RUN1,$RUN2" | jq -e 'has("metric_changes") and has("regressions") and has("fixes") and has("stable_count")'

# 5) GET /eval-runs/:id/cases?only_failed=true 返 passed=false 子集
curl -fsS -H "Authorization: Bearer $TOKEN" "$URL/eval-runs/$RUN1/cases?only_failed=true" | jq -e 'all(.[]; .passed == false)'

# AC6 经 adapter Contract v1（D1）— 由 task-7.1 conformance suite 在 phase-7 兜底验证（本 phase 经 unit test 已覆盖）
```

- [x] 上述 5 条命令全过（chore/phase-6-done 跑实测于 2026-05-24 — RUN1/RUN2 trigger + schema_version=v1 + metrics + case_results + n=5 list + Comparison fields + onlyFailed all 5 steps ✅）

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R1 / R7**（Contract 漂移 / Core 可视化字段不足，概率中·影响高）：eval 指标与 case result 依赖 `EvalRun` must-have 字段（`metrics / case_results / schema_version` 等）；缺失须优雅降级 + 标注"Core 未提供"。
- **关联 Open Question**（Eval 指标口径）：recall@k / precision / 自定义由 Core Eval 定义，N 值（默认 5）与用例级 diff 粒度需 Core owner 确认后方可在 §6 收口。
- **R4**（Mock 与真实 Adapter 漂移）：Mock 须按 `EvalRun` schema 产出可对比的多 run 数据，为 Phase 7 conformance 留接口。

## 8. Phase Definition of Done

- [x] 本 phase 所有 task spec Status = Done（task-6.1 PR #55 已 merge）
- [x] §6 阶段级 AC + 端到端 smoke 已填实且全过（chore/phase-6-done PR 实测）
- [x] 涉及模块 §9 Verification 全绿（unit-test 强制 — task-6.1 §10 7 verification 字段 + 83 vitest + Go eval 6 case ok）
- [x] eval run 持久化带 `schema_version`；默认保留并对比最近 5 次（N 可配置 — env CONSOLE_API_EVAL_DEFAULT_RECENT_N + MaxRecentN clamp 守门）
- [x] 用例级 diff + 失败 query + 指标变化均可展示（task-6.1 CaseDiffTable + FailedQueryList + MetricsDeltaChart 三组件）
- [x] feature 模块只经 `coreadapter` 调 Core（符合 D1；TEST-6.1.6 callCounterAdapter 计数守门）
- [x] PR 已按 team R6 PR-only 合入主干（PR #55 + 本 chore PR）
