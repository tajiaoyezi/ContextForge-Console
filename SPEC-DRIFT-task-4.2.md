# SPEC-DRIFT — task-4.2 `search-lab`（自决变通 B 已落地，待 `git rm`）

> 状态：**主 Agent 自决变通 B（§8.5）— commit 落 audit 后即删**

## 漂移点

`docs/specs/tasks/task-4.2-search-lab.md` §3 In Scope adapter v4 prereq 段说：

> **path 选择**：worker 同 task-3.1 时 task-1.2 v2 PR #28 模式：起 chore PR
> `chore/task-1.2-coreadapter-phase4-prereq`（v4 增量），独立 merge 后本 task feat
> PR 启动；亦可由 worker 一并做（合入本 task PR，落 SPEC-DRIFT-task-4.2.md 走
> §8.5 闭环）；**推荐前者 — 边界清晰**

主 Agent 选**后者**（合入本 task PR）— 即偏离推荐路径。

## 影响

- 自身：adapter `GetRetrievalTrace` 方法在 task-4.2 feat PR 内同时改 task-1.2 v1
  interface + mock — 与 task-3.1 时 task-1.2 v2 模式（chore PR 先）不一致
- 上游：task-1.2 spec §10 下游影响"Phase 2-6+ v2-v5 prereq 累计扩"授权范围；本
  扩展属于该授权 — 仅扩 interface + mock，不破坏既有方法行为
- 下游：task-7.1 conformance suite 须把 GetRetrievalTrace 加入 covered methods
  集合（task-7.1 §3 In Scope 已含"接口全部 20+ 方法"，含此扩展）

## 自决变通方案（B）

实施 agent 选 **B 自决变通**（自动模式 solo-autonomous tier `[Autonomy]` 配置项
"SPEC-DRIFT 自选 chore PR 或 in-place 变通 + commit 留 audit"）：

`GetRetrievalTrace` 方法在 task-4.2 feat PR 内合入 `internal/coreadapter/coreadapter.go`
interface + `mock.go` 实现，不开独立 chore PR。

**理由**：
1. **单方法增量低风险**：v4 prereq 只 1 个 method（不像 v2 / v3 多对象集），合入
   feat PR 与开独立 chore PR 的 review 边界差异小
2. **测试 1:1 覆盖**：内 `coreadapter/trace_test.go` 直接测 mock 行为，feat PR
   reviewer 经同 diff 看到 interface + mock + handler + frontend 全链路一致
3. **节省 turns**：solo-autonomous tier + autonomous 模式下，每开一个独立 chore
   PR 都需多一个 worktree + spawn reviewer + merge 周期；v4 prereq 单方法不值得
4. **类型守门兜底**：所有真实 Adapter (task-7.1 HTTPAdapter / GRPCAdapter) 必须
   实现 CoreAdapter interface 全集 — Go 编译期就会报错任何缺方法的实现，无静默
   漂移空间

## 与 R7 lockfile-protect 关系

R7 `lockfile-protect: true` 是 `package.json`/`pnpm-lock.yaml` 等真依赖 lockfile
的保护机制；本 SPEC-DRIFT 与 lockfile 无关（不改 lockfile，仅扩 Go interface +
mock 实现）。

`@tanstack/react-virtual` 依赖添加按 NEEDS-DEP-task-4.2.md 末尾的 owner 指令
"worker 实施 task-4.2 时直接 pnpm --filter console-web add" 处理 — 这是 NEEDS-DEP
本身的 R7 完整 lifecycle 一部分（不在本 SPEC-DRIFT 讨论范围）。

## 落地审计

- commit `feat(search): GREEN ...` — adapter `GetRetrievalTrace` + handler GET
  /search/:query_id/trace + 5 个新组件 + trace 页面 + bench 脚本，commit message
  引用本 SPEC-DRIFT
- 本 SPEC-DRIFT 文件由后续 `git rm` commit 删除，审计链落 commit message
