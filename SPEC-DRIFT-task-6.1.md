# SPEC-DRIFT — task-6.1 `eval`（自决变通 B 已落地，待 `git rm`）

> 状态：**主 Agent 自决变通 B（§8.5）— commit 落 audit 后即删**

## 漂移点

`docs/specs/tasks/task-6.1-eval.md` §5.2 / §3 In Scope adapter v5 prereq 段说：

> **上游 prereq**：task-1.2 coreadapter v5 增量（1 新方法 `TriggerEvalRun` + `EvalRunCreate`
> contractv1 type — 走独立 chore PR 同 task-3.1 时 task-1.2 v2 / task-5.1 时 v3 模式；
> 亦可由本 task worker 一并做

并在 §5.2 进一步明确：
> adapter v5 1 新方法若 task-1.2 v5 prereq chore PR 未先 merge → worker 同 task-3.1/5.1 时模式：
> 写 `SPEC-DRIFT-task-6.1.md` 或直接合入本 task PR 由 worker 一并做（推荐前者 — 边界清晰）。

主 Agent 选**后者**（合入本 task PR），并额外扩了 `contractv1.EvalRun` 添加 `Status`
字段 + 把 `CaseResults json.RawMessage` 改为 `[]CaseResult` typed slice — 这是
契约层面的演进。

## 影响

- 自身：adapter `TriggerEvalRun` + `EvalRunCreate` / `CaseResult` 两 contractv1 type
  + `EvalRun.Status` 字段 + `EvalRun.CaseResults []CaseResult` 在 task-6.1 feat PR 内
  同时改 — 与 task-3.1 时 task-1.2 v2 模式（chore PR 先）不一致
- 上游：task-1.2 spec §10 下游影响"Phase 2-6+ v2-v5 prereq 累计扩"授权范围；本扩展属
  于该授权 — adapter interface 新方法 + contractv1 typed 化 EvalRun.CaseResults 一并落地
- 下游：
  - task-7.1 conformance suite 须把 TriggerEvalRun 加入 covered methods 集合（task-7.1
    §3 In Scope 已含"interface 全部 20+ 方法"，含此扩展）
  - 现有 coreadapter_test.go EvalRun must-have 字段列表需加 `status`（已同 PR 改）

## 自决变通方案（B）

实施 agent 选 **B 自决变通**（autonomous mode `[Autonomy]` 配置项 "SPEC-DRIFT 自选
chore PR 或 in-place 变通 + commit 留 audit"）：

`TriggerEvalRun` 方法 + `EvalRunCreate` / `CaseResult` types + `EvalRun.Status` 字段 +
`EvalRun.CaseResults []CaseResult` 在 task-6.1 feat PR 内合入。

**理由**：
1. **单方法 + typed 化轻**：v5 prereq 1 个方法 + 2 个新 types + EvalRun.Status enum +
   CaseResults 从 RawMessage → typed slice；变化集中，commit boundary 清晰
2. **测试 1:1 覆盖**：eval_test.go 全套（6 case）+ coreadapter_test.go EvalRun must-have
   字段列表更新（加 "status"）— 全链路 RED/GREEN 真实通过
3. **节省 turns**：solo-autonomous tier + autonomous mode 下，每开独立 chore PR 多一个
   worktree + spawn reviewer + merge 周期；单方法增量不值得
4. **Go 编译期类型守门**：所有真实 Adapter (task-7.1 HTTPAdapter / GRPCAdapter) 必须
   实现 CoreAdapter interface 全集 — 缺方法 / 字段错位编译期报错，无静默漂移空间
5. **typed CaseResult 是 PRD 设计意图**：spec §5.3 显式列 `CaseResult struct` + 前端
   Zod schema 镜像；原 `json.RawMessage` 是 task-1.2 占位（PRD §Technical Approach 写
   case_results 字段未具结构化），task-6.1 把它落地是 R7 字段对齐的应有动作

## 与 R7 lockfile-protect 关系

R7 `lockfile-protect: true` 是 `package.json`/`pnpm-lock.yaml` 等 lockfile 保护机制；
本 SPEC-DRIFT 与 lockfile 无关（task-6.1 §5.2 注 "无新第三方依赖"）。

## 落地审计

- commit `feat(eval): GREEN ...` — adapter `TriggerEvalRun` + contractv1 typed 化 +
  store + service + handler + 7 个前端文件，commit message 引用本 SPEC-DRIFT
- 本 SPEC-DRIFT 文件由后续 `git rm` commit 删除，审计链落 commit message
