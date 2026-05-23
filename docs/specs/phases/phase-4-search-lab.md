# Phase 4: search-lab

**Status**: Done

> Status 取值同 `docs/s2v/standard.md` §10.5.1 状态机：Draft / Ready / In Progress / Done / Blocked / Waived。
> ⚠️ §6 含 `<TBD-by-user>`：该 phase 最后一个 task 完工/合并前必须填实（team §4 Gate 3 `s2v_preflight_phase` 强制；C1 集成兜底）。

**Related PRD**: `docs/prds/contextforge-console.prd.md` §Implementation Phases (Phase 4)
**Depends on**: Phase 2
**Parallel**: 是（可与 Phase 3 / 5 / 6 并行）

## 1. 阶段目标

**核心 happy path**：单 query 端到端检索调试与可视化对比。Search Lab 可输入 query、支持 vector/keyword/hybrid 三种检索参数、展示 top-k 与 score、source file、source chunk preview、citation、retrieval trace、rerank 前后排名；1000 条 mock result 虚拟滚动不卡；Search Lab BFF 额外开销有基准记录。

## 2. 业务价值

直接兑现 PRD **主要指标**："单 query 召回排查时间从 10-20min 降到 < 3min" + "'某文件为什么搜不到'定位 < 5min"。覆盖 PRD §User Flow 主流程（v1.0 核心场景）与 §Users & Context 场景 1（召回质量调试）/ 场景 3（Agent 答错根因下钻）。次要指标"核心用户每工作日 Search Lab 调试 query 数 ≥ 5"的载体。

## 3. 涉及模块

- `console-web/features/search-lab`：query 输入、检索参数配置、top-k 结果、score、rerank 前后排名、source chunk preview、citation、retrieval trace、参数对比
- 结果可视化组件（含 1000 条虚拟滚动；Trace Viewer；source chunk / citation 渲染，继承 redaction）
- 经 `console-api/internal/coreadapter` Contract v1 调用（**可先用 Mock / CLI Adapter**，不提前绑定真实 HTTP/gRPC Adapter）

## 4. 任务清单

> Spec 列用 phase 相对路径 `../tasks/task-X.Y-<name>.md`。本表由 `/s2v-init` 步 8 / `/s2v-add task` 维护。

| Task | 模块 | Spec |
|---|---|---|
| 4.1 | search-lab | `../tasks/task-4.1-search-lab.md` |
| 4.2 | search-lab | `../tasks/task-4.2-search-lab.md` |

## 5. 依赖关系

- **Depends on**: Phase 2（需安全收敛 + SSE + Core 健康检查；source/chunk preview 受 preview 开关与 redaction 约束）
- **Parallel**: 是——可与 Phase 3 / 5 / 6 并行；均仅依赖 Phase 2，功能域不重叠，经统一 `coreadapter` Contract v1 隔离

## 6. 阶段级验收标准 + 端到端 Smoke

> ✅ 2026-05-23 由 chore/draft-spec-batch PR #51 填实，task-4.1/4.2 worker 完工时跑过本节命令清单是 phase-4 Done 前置（`s2v_preflight_phase` C1 集成兜底）。

**参考（来自 PRD §Implementation Phases > Phase 验收标准 · Phase 4）**：
- Search Lab 可输入 query
- 支持 vector / keyword / hybrid 三种检索参数
- 可展示 top-k、score、source file、source chunk preview、citation、retrieval trace
- 可展示 rerank 前后排名
- 1000 条 mock result 虚拟滚动不卡
- Search Lab BFF 额外开销有基准记录

**端到端 smoke（全过才允许该 phase 收尾）**：

```bash
# AC1 Search Lab 可输入 query + AC2 三参数 + AC3 top-k/score/source/citation 渲染（task-4.1 兑现）
TOKEN=$(cat ~/.contextforge-console/token 2>/dev/null || cat $XDG_CONFIG_HOME/contextforge-console/token)
URL=http://127.0.0.1:8080/api/v1

# 1) POST /search 三参数（vector / keyword / hybrid）各跑一次，断言返 SearchResult[] + must-have 字段
for method in vector keyword hybrid; do
  curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d "{\"query\":\"hello\",\"workspace_id\":\"ws-mock-1\",\"retrieval_method\":\"$method\",\"top_k\":10}" \
    $URL/search | jq -e 'length > 0 and all(.[]; has("result_id") and has("score") and has("source_file_path") and has("chunk_text_preview") and has("citation"))'
done

# AC3 trace + AC4 1000 条虚拟滚动 + AC5 rerank 前后排名（task-4.2 兑现）
# 2) POST /search top_k=1000 → 经前端 <VirtualResultList> 虚拟滚动 + GET /search/:query_id/trace 拿 RetrievalTrace 渲染
QID=$(curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"query":"hello","workspace_id":"ws-mock-1","retrieval_method":"hybrid","top_k":1000}' \
  $URL/search | jq -r '.[0].query_id')
curl -fsS -H "Authorization: Bearer $TOKEN" $URL/search/$QID/trace | jq -e 'has("trace_id") and has("candidate_generation_steps") and has("rerank_steps") and has("scope_filter_result") and has("final_context_count")'

# AC6 BFF P95 基准记录（task-4.2 兑现）
# 3) tools/bench/search-lab-bff.sh 50 次跑 → 输出 docs/benchmarks/search-lab-bff-baseline.md
bash tools/bench/search-lab-bff.sh 50
test -f docs/benchmarks/search-lab-bff-baseline.md

# 前端集成（headless playwright，可选 — task-4.2 引入 @playwright/test 后启用）
# 4) /search-lab 页面渲染 + 点 "查看 trace" 跳转 + top_k=1000 虚拟滚动 ≥ 30fps（playwright 测帧率）
# pnpm --filter console-web exec playwright test --grep "phase-4-smoke" --reporter=line
```

- [x] 上述 4 条命令全过（chore/phase-4-done 跑实测于 2026-05-24 — step 1 三 method 全过 + step 2 top_k=1000 + trace OK + step 3 bench 50 次 mean=1.5ms P95=1.0ms << 300ms 目标 — 详 commit message）

## 7. 阶段级风险

关联 PRD §Technical Risks：
- **R2**（Search Lab 性能不达标，概率中·影响高 — 核心 happy path + 主指标）：BFF 仅编排不重处理；trace 懒加载/分页；虚拟滚动 + 列裁剪；本 phase 须产出 BFF 额外开销基准（Phase 7 回归）。
- **R6**（前端重数据内存压力，概率中·影响中）：Monaco 实例复用/按需销毁；trace 分段加载。
- **R7**（Core 可视化字段不足，概率中·影响高）：score/rerank 前后排名/chunk offset/citation/trace span 依赖 `SearchResult / RetrievalTrace / SourceChunk / Citation` must-have 字段；缺失须优雅降级 + 标注"Core 未提供"。

## 8. Phase Definition of Done

- [x] 本 phase 所有 task spec Status = Done（task-4.1 PR #52 / task-4.2 PR #53 均已 merge）
- [x] §6 阶段级 AC + 端到端 smoke 已填实且全过（chore/phase-4-done PR 跑实测 — 详 §6）
- [x] 涉及模块 §9 Verification 全绿（unit-test 强制 — task-4.1 §10 7709887 + task-4.2 §10 96a2ab4 + chore 提升 top_k 上限到 2000 后 74 vitest pass + 全 Go test ok）
- [x] Search Lab BFF 额外开销基准已记录（为 Phase 7 P95 < 300ms 验收提供基线 — docs/benchmarks/search-lab-bff-baseline.md 50 次实测 mean=1.5ms P95=1.0ms）
- [x] source chunk / memory / log 渲染继承 redaction 且受 preview 开关约束（task-4.1 D5 SCEN-4.1.4 + reviewer PR #52 Major fix audit log query 剥离）
- [x] feature 模块只经 `coreadapter` 调 Core（task-4.1 + task-4.2 各 callCounterAdapter / callCounterTraceAdapter 计数守门 SCEN-4.1.5 / SCEN-4.2.5）
- [x] PR 已按 team R6 PR-only 合入主干（PR #52 + PR #53 + 本 chore PR）
