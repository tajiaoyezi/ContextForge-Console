# SPEC-DRIFT: contractv1 interface 5 方法扩 — Phase 3 上游缺口

> **触发日期**: 2026-05-23
> **触发**: PR #23 (Phase 3 spec 推 Ready) reviewer subagent 找出 **M-1 Major** finding
> **关联 spec**: `docs/specs/tasks/task-1.2-coreadapter.md`（待扩 §3 In Scope + §5.3 接口签名 + Mock）
> **关联 phase**: Phase 3 workspace-index — 解本 SPEC-DRIFT 是 Phase 3 spec Draft→Ready 推进的**前置**
> **协议**: AGENTS.md §8.5 SPEC-DRIFT（主 agent 与 owner 协商裁决；worker 不得自改 spec 业务字段）

---

## 1. 漂移描述

PR #23 reviewer subagent (评论 https://github.com/tajiaoyezi/ContextForge-Console/pull/23#issuecomment-4523895935) 在 review 主 agent 起草的 Phase 3 spec 时发现：

- `task-3.1-jobs.md` §5.3 函数签名段引用 3 个方法：
  - `adapter.TriggerIndex(ctx, workspaceID)`
  - `adapter.CancelIndex(ctx, jobID)`
  - `adapter.ListActiveIndexJobs(ctx)`
- `task-3.2-workspace.md` §5.3 函数签名段隐含 2 个方法：
  - `CreateWorkspace(ctx, req)`
  - `UpdateConfigWorkspace(ctx, id, allowlist, denylist)`

实测 master `console-api/internal/coreadapter/coreadapter.go:22` `CoreAdapter` interface 当前方法：
```go
ContractVersion() string
GetWorkspace(ctx, id) (Workspace, error)
ListWorkspaces(ctx) ([]Workspace, error)
GetIndexJob(ctx, id) (IndexJob, error)
Search(ctx, req) (SearchResult, RetrievalTrace, error)
GetSourceChunk(ctx, id) (SourceChunk, error)
ListMemory(ctx, scope) ([]MemoryItem, error)
GetEvalRun(ctx, id) (EvalRun, error)
StreamObservability(ctx) (<-chan ObservabilityEvent, error)
Health(ctx) (CoreHealth, error)
```

**5 个方法不存在**：`TriggerIndex / CancelIndex / ListActiveIndexJobs / CreateWorkspace / UpdateConfigWorkspace`。

## 2. 漂移类型 — D1 边界变更（非 R7 依赖）

- **R7 依赖**：worker 实施时发现需新增第三方包 → 写 `NEEDS-DEP-task-X.Y.md` → 主 agent 开独立 chore/dep-* PR
- **D1 边界变更（本案）**：扩 `CoreAdapter` interface 5 方法，影响：
  - `internal/coreadapter/coreadapter.go` interface 签名（**业务字段**）
  - `internal/coreadapter/mock.go` Mock 实现（业务字段）
  - `internal/coreadapter/contractv1/*` struct 可能加新类型（如 `WorkspaceCreate` 入参）
  - `docs/specs/tasks/task-1.2-coreadapter.md` §3 In Scope + §5.3 接口签名（**业务契约**）

属于 §8.5 SPEC-DRIFT 范畴：worker 不得自己改 task-1.2 spec 业务字段，必须主 agent 与 owner 协商裁决（本文件即起草动作）。

## 3. 三选项

### 选项 A：扩 task-1.2 spec + 开 chore PR 实施（**主 agent 推荐**）

**做法**：

1. **主 agent 推 task-1.2 spec**（chore PR `chore/task-1.2-coreadapter-phase3-prereq`）：
   - §3 In Scope 段加 "Phase 3 prereq: TriggerIndex / CancelIndex / ListActiveIndexJobs / CreateWorkspace / UpdateConfigWorkspace 5 方法"
   - §5.3 接口签名段加 5 方法签名（含参数 / 返回值类型）
   - §10 Completion Notes 加 "v2 (2026-05-23): coreadapter interface 5 方法扩 — chore/task-1.2-coreadapter-phase3-prereq PR" 登记
2. **派 worker 实施 chore PR**（worker 从可派档位选；当前 codex / agy / droid 都在跑，opencode 备选 / 等空闲）：
   - 改 `coreadapter.go` 加 5 方法到 interface
   - 改 `mock.go` 加 5 方法 Mock 实现
   - 加 contractv1 类型（如 `WorkspaceCreate` 如需）
   - 加单测（每个方法 1 个基础测 + Mock 状态机覆盖）
3. **merge 后解封 Phase 3 spec 推 Ready** — 主 agent 重推 task-3.1/3.2/phase-3 Draft→Ready

**5 方法签名草案**（owner review 修正）：

```go
// IndexJob 操作（Phase 3 task-3.1 jobs 调）
//
// TriggerIndex 触发新索引任务（trigger_source 由 Console handler 注入）
// 返回新建的 IndexJob 完整对象 (must-have 字段全；status="queued")
TriggerIndex(ctx context.Context, workspaceID string) (contractv1.IndexJob, error)

// CancelIndex 取消任务（异步：Core 接受后返回，实际状态变 cancelled 经 reconcile 同步）
// jobID 不存在 / 已终态 → 返 error（caller 解码 error 决定 412 / 404）
CancelIndex(ctx context.Context, jobID string) error

// ListActiveIndexJobs 列所有 active 任务（queued / running 状态；不含终态）
// reconciler 周期调用对账 store 与 Core 差异
ListActiveIndexJobs(ctx context.Context) ([]contractv1.IndexJob, error)

// Workspace 操作（Phase 3 task-3.2 workspace 调）
//
// CreateWorkspace 创建新 workspace（name + root_path + 可选 config）
// 返回新建的 Workspace 完整对象（must-have 字段全）
CreateWorkspace(ctx context.Context, req contractv1.WorkspaceCreate) (contractv1.Workspace, error)

// UpdateConfigWorkspace 更新 workspace 配置（allowlist / denylist，对应 PRD 索引规则 glob）
// 仅改 config_snapshot 内 allowlist/denylist 字段，不动 name / root_path / status
UpdateConfigWorkspace(ctx context.Context, id string, allowlist, denylist []string) (contractv1.Workspace, error)
```

**新增 contractv1 类型草案**：

```go
// contractv1.WorkspaceCreate — CreateWorkspace 入参
type WorkspaceCreate struct {
    Name      string   `json:"name"`
    RootPath  string   `json:"root_path"`
    Allowlist []string `json:"allowlist,omitempty"`
    Denylist  []string `json:"denylist,omitempty"`
}
```

**优势**：
- 彻底解 Phase 3 阻塞
- coreadapter interface 完整后 Phase 4-7 同款节律可复用（Phase 4 已在 interface / Phase 5/6/7 后续添加）
- task-1.2 §10 v2 登记保持 spec 演进可审计

**代价**：1 个 chore PR 工作量 ≈ task-2.1 一半（5 方法 + Mock + Test ≈ 100-200 行 Go）。

### 选项 B：改 task-3.1/3.2 §5.3 用 what's there + R7 hedge（否决）

worker 实施 task-3.1 时遇到 5 方法缺失 → 写 `NEEDS-DEP-task-3.1.md` 走 R7 协议 → 主 agent 开同款 chore PR 扩 interface（结果一样但绕弯）。问题：把"主 agent 已知的 prereq"伪装成"worker 发现的 dep" — 不诚实，且 worker spawn 后再阻塞浪费工作量。

### 选项 C：撤回 Phase 3 推 Ready 决定（已 done by PR #23 关闭，但非长期方案）

PR #23 撤回是选项 C 的临时执行。长期撤回不解决问题；task-2.2 Done 后仍需选 A。

## 4. owner 决策点

**主 agent 推荐选项 A**。owner（用户 tajiaoyezi）拍板：

| 决策点 | 内容 | 主 agent 默认建议 |
|---|---|---|
| **D1** | 5 方法签名草案（特别是返回值类型 + 参数命名）是否符合 PRD §Technical Approach Contract v1 must-have 字段语义？ | 上述草案符合；返回值用 `contractv1.IndexJob / Workspace` 完整对象 |
| **D2** | `WorkspaceCreate` struct 是否新建独立类型？ | 新建（避免 `Workspace` struct 同时承担"输出"和"输入"语义） |
| **D3** | Mock 实现的"假数据"行为？ | TriggerIndex 返新 IndexJob status="queued"；CancelIndex 改 mock state；ListActiveIndexJobs 返 mock 列表；CreateWorkspace 新建 mock；UpdateConfig 改 mock 内字段 |
| **D4** | 实施 chore PR 派给哪个 worker？timing 是 task-2.2 merge 前还是后？ | 派 opencode（当前唯一空闲常驻+备选档 worker）；timing 立即派（与 task-2.2 / 其他 3 chore PR 并行；merge 顺序由主 agent 协调） |

## 5. 主 agent 等 owner 回复

owner 回复 "选 A + D1/D2/D3/D4 默认建议 OK" → 主 agent 立即：
1. 起草 task-1.2 spec v2 (§3 / §5.3 / §10) chore PR 草稿
2. 写 dispatch 落盘 `_dispatch/sessions/2026-05-23-chore-task-1.2-coreadapter-phase3-prereq/01-<agent>__chore-task-1.2.md`
3. 派对应 worker session

owner 回复 "D2 改 D3 改..."等具体修正 → 主 agent 按 owner 修正起草。

owner 回复 "选项 A 暂缓" → Phase 3 spec 继续 Draft，主 agent 不动 task-1.2 spec。

---

> 本文件落盘到仓库根（与 BLOCKED-* / NEEDS-DEP-* 同款约定）— 入 git 作为 spec 演进审计链；解 SPEC-DRIFT 后由主 agent `git rm` 删除（§8.5 闭环规范）。
