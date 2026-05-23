# Task `1.2`: `coreadapter`

> ⚠️ **Status: Draft** — 此 spec 含两类待处理项，**禁止进入实施阶段**。
>
> 进入实施前必做：1) 填空所有 `<TBD-by-user>`（§3 / §4 / §5.2 / §5.3）；2) 审核 init 推导的 §6 AC / §7 / §9，发现偏差直接改内容；3) Status 改 `Ready`。
> Agent 检测到 `Status: Draft` 必须主动停下并提示用户。详见 `docs/s2v/standard.md` §10.5.1。

**Status**: Done

> Allowed values: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：claude-1）
**Related Phase**: Phase 1 (`docs/specs/phases/phase-1-foundation.md`)
**Dependencies**: task-1.1（聚合脚本，验证依赖）

## 1. Background

Console 是 Core 之上的控制平面，所有 Core 操作只经版本化 Core Integration Contract v1 + `console-api/internal/coreadapter`（D1）。本 task 定义 Contract v1 接口与 **Mock Adapter**——它是 D6 决策的 Core 替身，让 Phase 3/4/5/6 在无真实 Core 时并行开发与回归（反指标"不绑死 Core 内部实现"的落地前提）。

## 2. Goal

`internal/coreadapter` 暴露 Contract v1 接口；Mock Adapter 实现该接口，可返回 workspace / search / memory / eval 假数据；Contract v1 must-have 字段清单首版落库并被 Mock 单测覆盖。feature 模块只能经此 adapter 访问 Core（无绕过）。

## 3. Scope

### In Scope
- `console-api/internal/coreadapter` Contract v1 Go interface 定义，覆盖 PRD §Technical Approach「Contract v1 must-have 字段」的 10 个核心对象（Workspace / IndexJob / SearchRequest / SearchResult / RetrievalTrace / SourceChunk / Citation / MemoryItem / EvalRun / ObservabilityEvent）+ CoreHealth / AgentScope
- Mock Adapter 实现该 interface，返回符合 schema 的**确定性**假数据（供 Phase 3-6 并行开发与 conformance 测试）
- Contract 显式版本标识（v1）；must-have 字段缺失可被接口显式表达（为 R7 优雅降级留契约位）
- Go 单测（`go test ./...`，经 `tools/s2v-unit-test.sh` 的 console-api 腿）覆盖 §6 AC1-AC5

#### v2 (2026-05-23) — Phase 3 prereq 增量

> 触发：`SPEC-DRIFT-contractv1-phase-3-prereq.md` (owner 拍板选 A) — `chore/task-1.2-coreadapter-phase3-prereq` PR #N。
> 已 Done spec v2 增量改 §3 / §5.3 / §7 业务字段，属 §8.5 SPEC-DRIFT 范畴（不返工 RED→GREEN 全套实施全栈）。

In Scope 追加：

- `CoreAdapter` interface 5 方法（IndexJob 操作 3 + Workspace 操作 2）
- `contractv1.WorkspaceCreate` 新独立 struct
- `MockAdapter` 对应 5 方法实现 + state 扩展
- 单测 TEST-1.2-v2.1~v2.5 覆盖 5 方法 Mock 行为

#### v3 (2026-05-23) — Phase 5 prereq 增量

> 触发：task-5.1 (memory-ops) spec 推 Ready（PR #45 merged）；spec §5.2 / §5.3 引用 adapter 4 memory 方法不存在 master coreadapter — 同 task-3.1 时 task-1.2 v2 PR #28 模式，独立 chore PR 落地 adapter 扩，task-5.1 feat PR 仅聚焦 memory feature。

In Scope 追加：

- `CoreAdapter` interface 4 memory 方法（GetMemory / PinMemory / DeprecateMemory / SoftDeleteMemory）
- `contractv1.MemoryOperation` 新独立 struct（API 层 memory operation record 表达；schema_version 字段对齐 D3 ADR）
- `MockAdapter` 对应 4 方法实现 + memory state map 扩展
- 单测 TEST-1.2-v3.1~v3.4 覆盖 4 方法 Mock 行为

### Out Of Scope
- 真实 HTTP / gRPC / CLI Adapter 实现（见 task-7.1）
- console-api Gin 路由 / OpenAPI（见 task-1.3）；store / migration（见 task-1.4）；任何 feature 业务逻辑
- Core 算法实现（D1：Console 不重实现 Core）

## 4. Users / Actors

- `console-api` BFF 及后续 feature 模块（jobs/search/memory/eval/observability）：仅经 `coreadapter` interface 访问 Core，禁绕过直连 Core 内部存储或未版本化 API（D1）
- Mock Adapter：作 Phase 3-6 无真实 Core 时的并行开发替身，及 task-7.1 conformance test 的金标准对照

## 5. Behavior Contract

Contract v1 接口（Workspace/IndexJob/SearchRequest/SearchResult/RetrievalTrace/SourceChunk/Citation/MemoryItem/EvalRun/ObservabilityEvent + CoreHealth/AgentScope）的方法签名与 must-have 字段；Mock Adapter 返回符合 schema 的确定性假数据。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Technical Approach「Core Integration Contract v1 字段分级」+「Contract v1 must-have 字段」（单一事实源）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1 架构：唯一边界，禁绕过）
- `docs/decisions/adr-008-contract-v1-adapters.md`（D8 兼容性：锚定 Contract v1 + 四 Adapter 形态）
- `docs/specs/tasks/task-1.1-tooling.md`（聚合脚本，验证依赖）
- 对应 BDD：`test/features/coreadapter.feature`

### 5.2 Imports
- Go 标准库：`context`、`time`、`encoding/json`
- Console 内部 domain 类型包（本 task 新建，承载 Contract v1 must-have 字段 struct）
- **不引入真实 Core SDK / Core 内部包**（D1：经 Contract 解耦，Mock 与真实 Adapter 均只依赖本 interface）

### 5.3 函数签名
- `coreadapter.CoreAdapter` Go interface（单一边界），按 PRD §Technical Approach must-have 字段表定义方法骨架，建议形态：
  - `GetWorkspace(ctx, id) (Workspace, error)` / `ListWorkspaces(ctx) ([]Workspace, error)`
  - `GetIndexJob(ctx, id) (IndexJob, error)` / `Search(ctx, SearchRequest) (SearchResult, RetrievalTrace, error)`
  - `ListMemory(ctx, AgentScope) ([]MemoryItem, error)` / `GetEvalRun(ctx, id) (EvalRun, error)`
  - `StreamObservability(ctx) (<-chan ObservabilityEvent, error)` / `Health(ctx) (CoreHealth, error)`
  - 每个返回 struct 字段严格对齐 PRD must-have 字段；字段缺失经显式可选语义（如 `*T` 指针 / `(v, ok)` / `FieldAvailability`）表达，禁静默零值（R7）
  - `MockAdapter` 实现 `CoreAdapter`，返回确定性假数据
- 精确签名由 claude-1 实施时按 PRD must-have 字段表落地（§6 AC1 约束：覆盖全部 10 对象 must-have 字段）

#### v2 (2026-05-23) — Phase 3 prereq 5 方法签名 + WorkspaceCreate

```go
// IndexJob 操作（Phase 3 task-3.1 jobs 调；v2 prereq）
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

// Workspace 操作（Phase 3 task-3.2 workspace 调；v2 prereq）
//
// CreateWorkspace 创建新 workspace（name + root_path + 可选 config）
// 返回新建的 Workspace 完整对象（must-have 字段全）
CreateWorkspace(ctx context.Context, req contractv1.WorkspaceCreate) (contractv1.Workspace, error)

// UpdateConfigWorkspace 更新 workspace 配置（allowlist / denylist，对应 PRD 索引规则 glob）
// 仅改 config_snapshot 内 allowlist/denylist 字段，不动 name / root_path / status
UpdateConfigWorkspace(ctx context.Context, id string, allowlist, denylist []string) (contractv1.Workspace, error)
```

新增 contractv1 类型：

```go
// WorkspaceCreate —— CreateWorkspace 入参（Phase 3 prereq v2 / SPEC-DRIFT D2）。
// 避免 Workspace 同时承担 "输出" 与 "输入" 语义。
type WorkspaceCreate struct {
	Name      string   `json:"name"`
	RootPath  string   `json:"root_path"`
	Allowlist []string `json:"allowlist,omitempty"`
	Denylist  []string `json:"denylist,omitempty"`
}
```

#### v3 (2026-05-23) — Phase 5 prereq 4 memory 方法签名 + MemoryOperation

```go
// Memory 操作（Phase 5 task-5.1 memory 调；v3 prereq）
//
// GetMemory 拿单 memory 详情（含 source_type/source_ref/content_preview/availability）
GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error)

// PinMemory 标记重要（Core 落 metadata.pinned=true）— 非破坏性
PinMemory(ctx context.Context, memoryID string) error

// DeprecateMemory 标记过期/污染（Core 落 status="deprecated"）— 破坏性
DeprecateMemory(ctx context.Context, memoryID string) error

// SoftDeleteMemory 软删除（Core 落 status="soft_deleted" + 30 天 TTL）— 破坏性，不调 hard delete
SoftDeleteMemory(ctx context.Context, memoryID string) error
```

新增 contractv1 类型：

```go
// MemoryOperation —— task-5.1 §5.3 MemoryOpsStore 落库 API 层表达；
// schema_version 字段对齐 D3 ADR 同款 schema 演进约定（PRD §Implementation Phases · Phase 5 验收 AC5 落 schema_version）。
type MemoryOperation struct {
	ID            string            `json:"id"`
	MemoryID      string            `json:"memory_id"`
	OpType        string            `json:"op_type"` // pin / deprecate / soft_delete
	Actor         string            `json:"actor"`
	CreatedAt     time.Time         `json:"created_at"`
	SchemaVersion string            `json:"schema_version"`
	Metadata      map[string]any    `json:"metadata,omitempty"`
	Availability  FieldAvailability `json:"field_availability"`
}
```

## 6. Acceptance Criteria

<!-- 渲染规则（模式 A：完整给值 + PRD 引用标注）：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Technical Approach「Contract v1 must-have 字段」): `internal/coreadapter` 定义 Contract v1 接口，覆盖 Workspace / IndexJob / SearchRequest / SearchResult / RetrievalTrace / SourceChunk / Citation / MemoryItem / EvalRun / ObservabilityEvent 的 must-have 字段
- [ ] **AC2** (PRD §Implementation Phases · Phase 1 验收): Mock Adapter 实现该接口，可返回 workspace / search / memory / eval 的确定性假数据
- [ ] **AC3** (PRD §Decisions Log D1 / §Technical Approach 关键模块边界): `coreadapter` 是 Console↔Core 唯一边界；提供接口契约使 feature 模块无需也无法绕过 adapter 直连 Core 内部存储或未版本化 API
- [ ] **AC4** (PRD §Technical Approach「Contract v1 字段分级」): must-have 字段缺失时接口可表达"Core 未提供必需字段"（为 R7 优雅降级 + 健康检查提示留契约位）
- [ ] **AC5** (PRD §Decisions Log D8): Contract 显式带版本标识（v1），为破坏性变更走 Contract v2 不强升留扩展点

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-1.2.1 | TEST-1.2.1 | - | unit-test | Done |
| AC2 | SCEN-1.2.2 | TEST-1.2.2 | - | unit-test | Done |
| AC3 | SCEN-1.2.3 | TEST-1.2.3 | - | unit-test | Done |
| AC4 | SCEN-1.2.4 | TEST-1.2.4 | - | unit-test | Done |
| AC5 | SCEN-1.2.5 | TEST-1.2.5 | - | unit-test | Done |
| AC1 (v2-prereq) | SCEN-1.2-v2.1 | TEST-1.2-v2.1 | - | unit-test | Done |
| AC1 (v2-prereq) | SCEN-1.2-v2.2 | TEST-1.2-v2.2 | - | unit-test | Done |
| AC1 (v2-prereq) | SCEN-1.2-v2.3 | TEST-1.2-v2.3 | - | unit-test | Done |
| AC1 (v2-prereq) | SCEN-1.2-v2.4 | TEST-1.2-v2.4 | - | unit-test | Done |
| AC1 (v2-prereq) | SCEN-1.2-v2.5 | TEST-1.2-v2.5 | - | unit-test | Done |
| AC1 (v3-prereq) | SCEN-1.2-v3.1 | TEST-1.2-v3.1 | - | unit-test | Done |
| AC1 (v3-prereq) | SCEN-1.2-v3.2 | TEST-1.2-v3.2 | - | unit-test | Done |
| AC1 (v3-prereq) | SCEN-1.2-v3.3 | TEST-1.2-v3.3 | - | unit-test | Done |
| AC1 (v3-prereq) | SCEN-1.2-v3.4 | TEST-1.2-v3.4 | - | unit-test | Done |

> AC1 仍是 PRD §Technical Approach Contract v1 must-have 字段覆盖；v3 增量 4 方法继续在 AC1 语义内（更全面覆盖 MemoryItem 字段交互），不新加 AC。

## 8. Risks

- **R1**（Contract v1 未冻结/漂移，高·高）：本 task 首版即"契约金标准"，须显式版本化 + 契约测试守门。
- **R4**（Mock 与真实 Adapter 漂移，中·中）：Mock 须严格贴 must-have 字段 schema，为 Phase 7 conformance test 留接口。
- **R7**（Core 可视化字段不足，中·高）：接口须能表达字段缺失语义。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-17
- **改动文件**：
  - `console-api/go.mod`（新增 — 本 task 建立 console-api Go 模块，stdlib-only 无第三方依赖）
  - `console-api/internal/coreadapter/coreadapter.go`（新增 — `CoreAdapter` 单一边界接口，AC3/§5.3）
  - `console-api/internal/coreadapter/contractv1/contractv1.go`（新增 — Contract v1 domain 包：10 must-have 对象 + CoreHealth/AgentScope + FieldAvailability + ContractVersion，AC1/AC4/AC5）
  - `console-api/internal/coreadapter/mock.go`（新增 — `MockAdapter` 确定性假数据，AC2）
  - `console-api/internal/coreadapter/coreadapter_test.go`（新增 — TEST-1.2.1~1.2.5）
  - `docs/specs/tasks/task-1.2-coreadapter.md`（流程字段：Status / §7 追踪表 / §10）
- **commit 列表**：
  - `c1a78e4` docs(spec): task-1.2 进入实施 (Status: Ready → In Progress)
  - `a49a5d0` test(coreadapter): 加 SCEN-1.2.1~1.2.5 共 5 个 RED 测试 + §5.3 可编译骨架 + go.mod
  - `b0cce64` feat(coreadapter): 实现 Contract v1 接口 + 12 对象 must-have 字段 + 确定性 Mock，通过全部 5 个测试
  - `84cf38e` docs(spec): 回填 task-1.2 §10 Completion Notes (Status: Done)
  - `7109bd1` docs(adapter): 标记 task-1.2 为 Done
  - （随后）docs(spec): §10 commit 列表 hash 补实（PR#4 review 🟢-2，自引用提交不可自填 hash）
- **§9 Verification 结果**：
  - install: ✅（`bash tools/s2v-install.sh` → `go mod download` 无依赖；console-web 腿 skip — 本 task 不含前端）
  - typecheck: ✅（`bash tools/s2v-typecheck.sh` → `go vet ./...` 零问题）
  - unit-test: 5 passed / 0 failed（`bash tools/s2v-unit-test.sh`：TEST-1.2.1~1.2.5 全过；另 leg0 tooling self-test 10 passed / 0 failed；console-web 腿 skip）
- **剩余风险 / 未做项**：
  - 冷启动豁免：本 task 为首个建立 `console-api/` Go 模块的 task，步 3 helper 判定 greenfield，基线 install/typecheck/unit-test 跳过（步 6/7 建好后已正常强制并全绿）。
  - Contract v1 部分子 schema（`config_snapshot` / `case_results` 用 `json.RawMessage`；`candidate_generation_steps` / `rerank_steps` 用 `[]string`）按 D1 不绑死 Core 内部表示，子结构待与 Core owner 对齐定稿（R1 / PRD 开放问题「Contract v1 定稿主导权」）。`CoreHealth` / `AgentScope` 子字段 PRD 未枚举，按 Phase 2 验收 +「按 scope 浏览」语义最小建模，待核对（PRD 开放问题「可视化字段齐备性」）。
  - REFACTOR 段无（无重复/坏味，按 implement 步 8 规则跳过，非遗漏）。
- **下游 task 影响**：
  - task-1.3（console-api Gin/OpenAPI 骨架，依赖 1.2）：经 `coreadapter.CoreAdapter` + `contractv1` 访问 Core，不直连。
  - task-7.1（真实 HTTP/gRPC/CLI Adapter + conformance）：以本 `MockAdapter` 为金标准对照；须实现含 `GetSourceChunk(ctx,id)` 在内的全部接口方法（该方法按 §5.3「精确签名由 claude-1 落地，AC1 覆盖全部 10 对象」授权新增，使 SourceChunk must-have 字段经唯一边界可达，非 §6 AC 变更）。
  - Phase 3-6（jobs/search/memory/eval/observability）：基于本 Contract v1 接口 + Mock 在无真实 Core 时并行开发与回归。

## v2 (2026-05-23) — Phase 3 prereq

- **触发**: PR #23 (Phase 3 spec 推 Ready) reviewer 找出 M-1 Major；主 agent 起草 `SPEC-DRIFT-contractv1-phase-3-prereq.md`；owner 拍板选 A
- **改动文件**:
  - `console-api/internal/coreadapter/coreadapter.go`（interface 加 5 方法）
  - `console-api/internal/coreadapter/mock.go`（加 5 Mock 实现 + state 扩展）
  - `console-api/internal/coreadapter/contractv1/contractv1.go`（加 WorkspaceCreate type）
  - `console-api/internal/coreadapter/coreadapter_test.go`（加 TEST-1.2-v2.1~v2.5）
  - `docs/specs/tasks/task-1.2-coreadapter.md`（§3 / §5.3 / §7 / §10 v2 增量）
  - `SPEC-DRIFT-contractv1-phase-3-prereq.md`（**主 agent merge 后 git rm** — §8.5 闭环规范）
- **commit 列表**（master rebase 后实际 hash；worker 原 worktree hash 在 PR #28 history 可查）:
  - `5f43c0c` test(coreadapter): TEST-1.2-v2.* RED
  - `b1708e1` feat(coreadapter): 5 方法 + WorkspaceCreate type + Mock
  - `48ab7ca` docs(spec): task-1.2 v2 §3/§5.3/§7/§10 增量
- **§9 Verification 结果**：
  - install: ✅
  - typecheck: ✅
  - unit-test: 10 passed / 0 failed（5 原 TEST-1.2.* + 5 新 TEST-1.2-v2.*）
- **下游影响**：Phase 3 spec 推 Ready 解封；主 agent 重启 chore/phase-3-ready 分支（PR #23 已关闭，新 chore PR 复用 spec 草稿）

## v3 (2026-05-23) — Phase 5 prereq

- **触发**: task-5.1 (memory-ops) spec 推 Ready (PR #45 merged)；spec §5.2/§5.3 引用 4 memory 方法不存在 master coreadapter；与主 agent / owner 协商采独立 chore PR 模式（同 task-3.1 时 task-1.2 v2 PR #28 路径）
- **改动文件**:
  - `console-api/internal/coreadapter/coreadapter.go`（interface 加 4 memory 方法）
  - `console-api/internal/coreadapter/mock.go`（加 4 Mock 实现 + memories state map）
  - `console-api/internal/coreadapter/contractv1/contractv1.go`（加 MemoryOperation type）
  - `console-api/internal/coreadapter/coreadapter_test.go`（加 TEST-1.2-v3.1~v3.4）
  - `docs/specs/tasks/task-1.2-coreadapter.md`（§3 / §5.3 / §7 / §10 v3 增量）
- **commit 列表**:
  - `55b6a89` test(coreadapter): TEST-1.2-v3.* RED
  - `28b5219` feat(coreadapter): 4 memory 方法 + MemoryOperation type + Mock
  - `<short-hash-docs>` docs(spec): task-1.2 v3 §3/§5.3/§7/§10 增量（自引用提交不可自填 hash —— 主 agent merge 后回填，同 v2 模式）
- **§9 Verification 结果**：
  - install: ✅
  - typecheck: ✅
  - unit-test: 14 passed / 0 failed（10 历史累计 TEST-1.2.* + TEST-1.2-v2.* + 4 新 TEST-1.2-v3.*）
- **下游影响**：task-5.1 (memory-ops) feat PR 可启动；worker 经 adapter 4 新方法直接调 Core（v3 prereq 已落实）
