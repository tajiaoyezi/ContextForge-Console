# Task `5.1`: `memory`

**Status**: Done

> Allowed: `Draft` · `Ready` · `In Progress` · `Blocked` · `Waived` · `Done`（§10.5.1）。
> Ready Gate 通过日期：2026-05-23（主 agent 推 Draft→Ready；§3/§4/§5.2/§5.3 基于 PRD §Technical Approach `MemoryItem` must-have 字段 + §Implementation Phases · Phase 5 验收 + §Open Questions（Memory 治理数据策略 已收口 v1.0 仅 soft delete）推导落地，与 owner 协商裁决）。

**Priority**: P0
**Owner**: `tajiaoyezi`（实施 agent：待派工时定，候选 `claude-work-1`（优先）/ `codex` / `agy` / `droid`）
**Related Phase**: Phase 5 (`docs/specs/phases/phase-5-memory-ops.md`)
**Dependencies**: Phase 2（task-2.1 security——`/api/v1/memory/*` 受 Auth/Readonly/Confirm/Preview middleware 保护；task-2.2 observability——operation 经 `Hub.Publish` SSE 推送 memory_op_recorded 事件）；task-1.4 store（memory_ops 持久化经 PostgreSQL + migration `0003_memory_ops`）；task-1.5（console-web Next.js/RHF/Zod/TanStack/Tailwind 装配）；task-3.2（复用 `_fetch.ts` + `ConfirmDialog` + Zod schema fail-closed pattern）；**上游 prereq**：task-1.2 coreadapter v3 增量（4 新方法 + MemoryOperation contractv1 type — 走独立 chore PR 同 task-3.1 时 task-1.2 v2 PR #28 模式；亦可由本 task worker 一并做）

## 1. Background

MemoryOps 记忆治理闭环兑现次要指标"完成 ≥ 1 种 memory 治理操作"，覆盖记忆污染治理场景。本 task 实现 `internal/memory` + `console-web/features/memory`：按 agent scope 浏览、inspect、pin、deprecate、soft delete，破坏性操作二次确认，operation record 带 `schema_version` 持久化。

## 2. Goal

可按 agent scope 浏览 memory item、inspect memory source、pin/deprecate/soft delete（soft delete/deprecate 二次确认），memory operation record 持久化并带 `schema_version`，operation history 可见。

## 3. Scope

### In Scope

- `console-api/internal/memory/` 新建包，**4 个职责模块**（同包，不同文件）：

  | 模块 | 文件 | 职责 |
  |---|---|---|
  | service | `service.go` | `Service` 编排核心：`ListMemoryByScope` / `GetMemory` / `PinMemory` / `DeprecateMemory` / `SoftDeleteMemory` / `ListOperationHistory`；mutation 经 `adapter.{Pin,Deprecate,SoftDelete}Memory` + 落 `MemoryOpsStore.Record(op)` + publish `Hub.Publish(ObservabilityEvent{event_type:"memory_op_recorded"})` |
  | history | `history.go` | operation record CRUD + `schema_version` 字段（v1.0 固定 `"v1"`，未来 schema 演进按 D3 同款约定）；`ListOperationHistory(filter)` 按 memory_id / op_type / time range 过滤 |
  | handler | `handler.go` | Gin handler 注册：`GET /api/v1/memory`（按 agent_id + scope 列表）/ `GET /api/v1/memory/:id`（详情含 source_type/source_ref，content_preview 受 task-2.1 PreviewMiddleware 约束）/ `POST /api/v1/memory/:id/pin`（**非破坏性，不挂 ConfirmMiddleware**）/ `POST /api/v1/memory/:id/deprecate`（**挂 ConfirmMiddleware** 双因子）/ `POST /api/v1/memory/:id/soft-delete`（**挂 ConfirmMiddleware** 双因子）/ `GET /api/v1/memory-ops/history`（operation history 含 schema_version）|
  | scope 工具 | `scope.go` | `AgentScope` 解析 query 参数（agent_id 必填 + scope 可选 default "session" + namespace 可选）→ `contractv1.AgentScope` 转换 + 校验 |

- `console-api/internal/store/memory_ops.go` 新建：`MemoryOpsStore` interface + `MemoryOpRecord` struct + `ErrMemoryOpNotFound` + `InMemoryMemoryOpsStore` impl（v1.0 fallback；migration `0003_memory_ops.up/down.sql` ready；切 pgx 留 v1.x issue 跟同 task-3.1 JobsStore 模式）

- **migration**: `console-api/internal/store/migration/migrations/0003_memory_ops.up.sql` 含 `CREATE TABLE memory_ops` 字段 `id / memory_id / op_type ENUM(pin,deprecate,soft_delete) / actor / created_at / schema_version / metadata jsonb` + 索引 `memory_id+created_at` / `op_type+created_at`；对应 `0003_memory_ops.down.sql` 反向 DROP

- `console-web/src/features/memory/` 新建 feature 模块：
  - 3 页面：`MemoryListPage` (`/memory`) / `MemoryDetailPage` (`/memory/[id]`) / `MemoryOpsHistoryPage` (`/memory/ops-history` 或合入 detail)
  - 共享组件：`MemoryScopeFilter` / `MemoryListItem` / `MemorySourcePreview`（preview 字段受 task-2.1 后端清空，前端兜底渲染"Preview 已禁用"）/ `OperationHistoryList`（badge + schema_version 标）/ 复用 task-3.2 `ConfirmDialog`
  - API 客户端：`lib/api/memory.ts` + `lib/api/memory-ops.ts`（复用 task-3.2 `_fetch.ts` + Zod schema fail-closed + 自动双因子注入 for deprecate/soft-delete）
  - 路由 wrapper：`app/memory/page.tsx` / `app/memory/[id]/page.tsx`（task-1.5 已有 `/memory-ops` placeholder → 本 task 重定向或覆盖为 `/memory/ops-history`）

- **装配点改动**：
  - `internal/httpapi/router.go` `NewRouter()` 加 `memSvc *memory.Service` 参数（在 task-3.2 第四次扩 `(adapter, secCfg, token, hub, probe, jobsSvc)` 基础上扩 `memSvc`，**第五次扩**）；deprecate/soft-delete 路由分组挂 `ConfirmMiddleware`；pin/list/get/history 走 Auth/Readonly/Preview middleware 链
  - `cmd/console-api/main.go` 启动序：`memOpsStore := store.NewInMemoryMemoryOpsStore()` → `memSvc := memory.NewService(adapter, memOpsStore, hub)` → `NewRouter(..., memSvc)`

- 配置：env 为主（`CONSOLE_API_MEMORY_*`）；v1.0 默认值：`HardDeleteEnabled=false`（hard delete 端点不注册）；`SoftDeleteTTL=720h`（30 天，由 Core / 后台清理 enforce，Console 只 publish event）

- Go 单测 + console-web Vitest 覆盖 §6 AC1-AC6

### Out Of Scope

- **hard delete 端点**（spec 内 v1.0 不实现；env `CONSOLE_API_MEMORY_HARD_DELETE_ENABLED=true` 开启 + 再次 ConfirmMiddleware 留 v1.x）— Open Question 已收口为 D5 secure-by-default 默认值
- bulk operations（批量 pin / deprecate / soft-delete）— v1.x；v1.0 单 memory 单操作
- memory edit（修改 content / source_ref / metadata）— Console 只**治理**不重 author memory（违反 D1 边界，author 属 Core 职责）
- 跨 workspace memory 聚合 / 全局搜索 — v1.x；v1.0 per agent_scope per workspace
- memory item 历史 diff / 版本树 — v1.x；v1.0 只看当前 + operation history 列表
- 真实 HTTP / gRPC Core Adapter — Phase 7 task-7.1；本 task 经 Mock Adapter 跑
- console-web i18n / 国际化 — v1.x

## 4. Users / Actors

- **本地开发者 / 平台工程师**（PRD 主要用户）：经 console-web 进 Memory 页 → 用 `<MemoryScopeFilter>` 选 agent_id + scope（默认 "session"）→ 列表渲染 memory item（status badge / hit_count / source_type）→ 点 item 进详情 → 看 source_type/source_ref/content_preview（preview 默认 disabled 时显示"Preview 已禁用"占位）→ 发现污染 memory 点 "Deprecate" → ConfirmDialog 二次确认 → POST `/memory/:id/deprecate` 自动注入 X-Confirm + ?confirm=true → 操作落 memory_ops 表 + SSE 推 `memory_op_recorded` event；治理流量 record 在 Ops History 面板查（含 schema_version）
- **次要指标统计**（PRD §Success Metrics "核心用户完成 ≥ 1 种 memory 治理操作"）：经 `Service.ListOperationHistory(filter)` 拉历史 op records 统计；本 task 落库支撑，统计 logic 留 task-7.2 跨链路聚合
- **安全 / 审计**：memory_ops 表所有 record 不删（即使 memory 本身 soft-delete）+ 含 actor 字段（v1.0 = "console-local"），为未来多用户场景预留审计 trace；hard delete 留 v1.x 的 enforce 链路保证审计前后一致
- **运维 / health 探针**：Core 不可达时 memory handler 立即返 503（不挂起请求；同 task-3.1 jobs handler 策略）；Mock Adapter 注入失败场景测 redaction fail-closed

## 5. Behavior Contract

按 agent scope 列 memory（对齐 `MemoryItem` must-have 字段）；soft delete/deprecate 需二次确认令牌；operation record 写入带 `schema_version`；memory content preview 继承 redaction、受 preview 开关约束。

### 5.1 Required Reading
- `docs/prds/contextforge-console.prd.md` §Implementation Phases Phase 5 验收 + §Technical Approach（`MemoryItem` must-have 字段 / 页面 IA MemoryOps）+ §Open Questions（Memory 治理数据策略）
- `docs/decisions/adr-001-coreadapter-single-boundary.md`（D1）+ `docs/decisions/adr-003-postgres-redis-persistence.md`（D3：schema_version）+ `docs/decisions/adr-005-secure-by-default.md`（D5：二次确认/preview）
- `docs/specs/tasks/task-2.1-security.md` + `docs/specs/tasks/task-1.4-store.md`（上游：安全收敛 + store）
- 对应 BDD：`test/features/memory.feature`

### 5.2 Imports

- **后端 Go 标准库**：`context` / `database/sql` / `encoding/json` / `errors` / `fmt` / `net/http` / `sync` / `time`
- **后端已有第三方**（task-1.3/1.4 R7 加入，本 task **不新增**）：`github.com/gin-gonic/gin` / `github.com/jackc/pgx/v5`（依 task-1.4 实际选型）
- **后端 Console 内部**：
  - `internal/coreadapter`（经 `adapter.ListMemory(ctx, scope)` + 4 新方法 `adapter.{GetMemory,PinMemory,DeprecateMemory,SoftDeleteMemory}(ctx, memoryID)` — 4 方法由 task-1.2 coreadapter v3 prereq 提供 / 未提供则本 task worker 同 task-3.1 时 task-1.2 v2 PR #28 模式 R7 协议补）
  - `internal/coreadapter/contractv1`（`MemoryItem` struct 已存在 + `AgentScope` 已存在 + 新增 `MemoryOperation` struct — `op_type / memory_id / created_at / schema_version / actor`）
  - `internal/observability`（`Hub.Publish` 推 `memory_op_recorded` 事件）
  - `internal/security`（memory handler 受 `AuthMiddleware` / `ReadonlyMiddleware` / `PreviewMiddleware` 保护；deprecate/soft-delete 路由额外挂 `ConfirmMiddleware`）
  - `internal/store`（`MemoryOpsStore` interface 经 task-1.4 store layer 实现 — v1.0 InMemory fallback）
- **前端已有第三方**（task-1.5 R7 加入，本 task **不新增**）：`next` / `react` / `react-dom` / `@tanstack/react-query` / `react-hook-form` / `zod` / `@hookform/resolvers/zod` / `tailwindcss` / Vitest + `@testing-library/react`
- **前端 console-web 内部**：
  - `lib/api/_fetch.ts`（task-3.2 已建：apiFetch wrapper + Zod fail-closed + `confirm:true` 自动注入双因子）
  - `features/workspace/components/confirm-dialog`（task-3.2 已建）
  - 复用 task-1.5 / 3.2 已建 Layout / Header / Sidebar
- **不引入**：
  - 任何 state mgmt lib（Redux / Zustand）— TanStack Query cache 已够
  - 任何 form lib （已 RHF + Zod）
  - 任何 charting / dashboard 库（task-7.3 后续 phase 用）
  - `@tanstack/react-virtual`（v1.x 虚拟滚动，v1.0 普通分页）
  - i18n 库（v1.x）
  - hard delete 实施（spec §3 Out-of-Scope；v1.x）

> 本 task 无新第三方依赖；如发现需新增 → 写 `NEEDS-DEP-task-5.1.md` 走 R7。
> adapter v3 4 新方法若 task-1.2 v3 prereq chore PR 未先 merge → worker 同 task-3.1 时模式：写 `SPEC-DRIFT-task-5.1.md` 或直接合入本 task PR 由 worker 一并做（推荐前者 — 边界清晰）。

### 5.3 函数签名

**包内核心类型 + 9 个函数 / 方法**（service 7 含 NewService / ListMemoryByScope / GetMemory / PinMemory / DeprecateMemory / SoftDeleteMemory / ListOperationHistory + handler RegisterRoutes 1 + scope ParseScope 1）；**全节扩造 15+ 签名**（含下方 Store interface 4 + adapter v3 4 新方法 + contractv1.MemoryOperation type 1 + NewRouter 第五次扩签名 1）。精确签名由实施 agent 在 RED 阶段按本骨架落地。

```go
package memory

import (
    "context"
    "time"

    "github.com/gin-gonic/gin"

    "<module-path>/console-api/internal/coreadapter"
    "<module-path>/console-api/internal/coreadapter/contractv1"
    "<module-path>/console-api/internal/observability"
    "<module-path>/console-api/internal/security"
    "<module-path>/console-api/internal/store"
)

// ────────── Operation Type ──────────

type OpType string

const (
    OpPin         OpType = "pin"
    OpDeprecate   OpType = "deprecate"
    OpSoftDelete  OpType = "soft_delete"
)

// ────────── Service ──────────

type Service struct {
    adapter coreadapter.CoreAdapter
    store   store.MemoryOpsStore
    hub     *observability.Hub
}

func NewService(adapter coreadapter.CoreAdapter, opsStore store.MemoryOpsStore, hub *observability.Hub) *Service

// ListMemoryByScope 按 agent scope 列 memory
//   - 经 adapter.ListMemory(ctx, scope) 拿全量 → 应用 status filter（默认隐藏 soft_deleted）
//   - 返字段对齐 contractv1.MemoryItem must-have（memory_id / agent_scope / content_preview / source_type / source_ref / created_at / updated_at / hit_count / status）
//   - content_preview 由 task-2.1 PreviewMiddleware 在 handler 层清空（service 不重复，避免污染）
func (s *Service) ListMemoryByScope(ctx context.Context, scope contractv1.AgentScope, includeDeleted bool) ([]contractv1.MemoryItem, error)

// GetMemory 详情（含 source_type/source_ref/content_preview/availability）
//   - 经 adapter.GetMemory(ctx, memoryID)（adapter v3 新方法）
func (s *Service) GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error)

// PinMemory 标记重要 memory（非破坏性 — 不挂 ConfirmMiddleware）
//   - 经 adapter.PinMemory(ctx, memoryID)（adapter v3 新方法；Core 落 metadata.pinned=true）
//   - 落 MemoryOpsStore.Record（op_type="pin"）
//   - publish ObservabilityEvent (event_type="memory_op_recorded", source="memory", message="memory pinned")
func (s *Service) PinMemory(ctx context.Context, memoryID, actor string) error

// DeprecateMemory 标记过期/污染 memory（破坏性 — handler 挂 ConfirmMiddleware）
//   - 经 adapter.DeprecateMemory(ctx, memoryID)
//   - 落 MemoryOpsStore.Record（op_type="deprecate"）
//   - publish memory_op_recorded
func (s *Service) DeprecateMemory(ctx context.Context, memoryID, actor string) error

// SoftDeleteMemory 软删除 memory（破坏性 — handler 挂 ConfirmMiddleware）
//   - 经 adapter.SoftDeleteMemory(ctx, memoryID)（Core 落 status="soft_deleted" + 30 天 TTL recoverable）
//   - 落 MemoryOpsStore.Record（op_type="soft_delete"）
//   - publish memory_op_recorded
//   - 不调 hard delete（spec §3 Out-of-Scope）
func (s *Service) SoftDeleteMemory(ctx context.Context, memoryID, actor string) error

// ListOperationHistory 列 operation records（按 memory_id / op_type / time range 过滤）
type HistoryFilter struct {
    MemoryID string
    OpType   OpType
    Since    *time.Time
    Until    *time.Time
    Limit    int  // 默认 50；上限 200
}

func (s *Service) ListOperationHistory(ctx context.Context, filter HistoryFilter) ([]store.MemoryOpRecord, error)

// ────────── Handlers ──────────

// RegisterRoutes 路由注册（router.go 在 /api/v1 group 调用）
//   - 进 group：已挂 AuthMiddleware + ReadonlyMiddleware + PreviewMiddleware（task-2.1）
//   - 本函数额外在 deprecate / soft-delete 路由分组挂 ConfirmMiddleware（双因子 412）；pin / list / get / history **不**挂（pin 非破坏 / 后三个只读）
//   - GET /api/v1/memory                              listHandler (query: agent_id 必填 / scope default "session" / namespace 可选 / include_deleted 可选)
//   - GET /api/v1/memory/:id                          getHandler
//   - POST /api/v1/memory/:id/pin                     pinHandler
//   - POST /api/v1/memory/:id/deprecate               deprecateHandler (+ ConfirmMiddleware)
//   - POST /api/v1/memory/:id/soft-delete             softDeleteHandler (+ ConfirmMiddleware)
//   - GET /api/v1/memory-ops/history                  historyHandler (query: memory_id / op_type / since / until / limit)
func RegisterRoutes(rg *gin.RouterGroup, svc *Service, secCfg *security.Config)

// ────────── Scope 工具（scope.go）──────────

// ParseScope 从 Gin query 解析 AgentScope
//   - agent_id 必填，空 → 返 error
//   - scope 默认 "session"
//   - namespace 可选
func ParseScope(c *gin.Context) (contractv1.AgentScope, error)
```

**Store 接口签名**（`console-api/internal/store/memory_ops.go`）：

```go
package store

import (
    "context"
    "errors"
    "time"
)

var ErrMemoryOpNotFound = errors.New("memory op not found")

// MemoryOpRecord 内部表示（API 层经 contractv1.MemoryOperation 暴露）
type MemoryOpRecord struct {
    ID            string
    MemoryID      string
    OpType        string  // pin / deprecate / soft_delete
    Actor         string  // v1.0 = "console-local"
    CreatedAt     time.Time
    SchemaVersion string  // v1.0 固定 "v1"
    Metadata      map[string]any
}

type MemoryOpsStore interface {
    Record(ctx context.Context, rec MemoryOpRecord) error
    List(ctx context.Context, filter MemoryOpsFilter) ([]MemoryOpRecord, error)
    GetByID(ctx context.Context, id string) (MemoryOpRecord, error)
}

type MemoryOpsFilter struct {
    MemoryID string
    OpType   string
    Since    *time.Time
    Until    *time.Time
    Limit    int
}

// InMemoryMemoryOpsStore v1.0 fallback（同 task-3.1 InMemoryJobsStore 模式；
// v1.x 切 pgxMemoryOpsStore 见 issue 跟踪）
type InMemoryMemoryOpsStore struct {
    mu      sync.RWMutex
    records map[string]MemoryOpRecord  // by ID
}

func NewInMemoryMemoryOpsStore() *InMemoryMemoryOpsStore
```

**contractv1 新增**（`console-api/internal/coreadapter/contractv1/contractv1.go`）：

```go
// MemoryOperation —— task-5.1 §5.3 MemoryOpsStore 落库 API 层表达；
// schema_version 字段对齐 D3 ADR 同款 schema 演进约定（PRD §Implementation Phases · Phase 5 验收 AC5 落 schema_version）。
type MemoryOperation struct {
    ID            string            `json:"id"`
    MemoryID      string            `json:"memory_id"`
    OpType        string            `json:"op_type"`  // pin / deprecate / soft_delete
    Actor         string            `json:"actor"`
    CreatedAt     time.Time         `json:"created_at"`
    SchemaVersion string            `json:"schema_version"`
    Metadata      map[string]any    `json:"metadata,omitempty"`
    Availability  FieldAvailability `json:"field_availability"`
}
```

**adapter v3 4 新方法**（`console-api/internal/coreadapter/coreadapter.go`）：

```go
// Memory 操作（Phase 5 task-5.1 memory 调；v3 prereq）
//
// GetMemory 拿单 memory 详情（含 source_type/source_ref/content_preview/availability）
func GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error)

// PinMemory 标记重要（Core 落 metadata.pinned=true）— 非破坏性
func PinMemory(ctx context.Context, memoryID string) error

// DeprecateMemory 标记过期/污染（Core 落 status="deprecated"）— 破坏性
func DeprecateMemory(ctx context.Context, memoryID string) error

// SoftDeleteMemory 软删除（Core 落 status="soft_deleted" + 30 天 TTL）— 破坏性，不调 hard delete
func SoftDeleteMemory(ctx context.Context, memoryID string) error
```

**装配点改动**（修改 task-3.2 已挂载的 `internal/httpapi/router.go`）：

```go
// 改前（task-3.2）:
//   func NewRouter(adapter coreadapter.CoreAdapter, secCfg *security.Config, token string, hub *observability.Hub, probe *observability.HealthProbe, jobsSvc *jobs.Service) *gin.Engine

// 改后（task-5.1，第五次扩）:
func NewRouter(
    adapter coreadapter.CoreAdapter,
    secCfg *security.Config,
    token string,
    hub *observability.Hub,
    probe *observability.HealthProbe,
    jobsSvc *jobs.Service,
    memSvc *memory.Service,  // 新增
) *gin.Engine {
    // ...task-2.1/2.2/3.1/3.2 同款 middleware 链 + 端点...
    api := r.Group("/api/v1")
    api.Use(security.AuthMiddleware(secCfg, token))
    api.Use(security.ReadonlyMiddleware(secCfg))
    api.Use(security.PreviewMiddleware(secCfg))  // task-2.1 含此中间件，PreviewMiddleware 清 content_preview 字段；本 task 经此层透明工作

    api.GET("/events", observability.SSEHandler(hub))
    api.GET("/health/core", observability.HealthHandler(probe))

    jobs.RegisterRoutes(api, jobsSvc, secCfg)
    // workspace 路由（task-3.2）
    api.GET("/workspaces", workspace.ListHandler(adapter))
    api.POST("/workspaces", workspace.CreateHandler(adapter, secCfg))
    api.GET("/workspaces/:id", workspace.GetHandler(adapter))
    workspacePatchGroup := api.Group("", security.ConfirmMiddleware(secCfg))
    workspacePatchGroup.PATCH("/workspaces/:id/config", workspace.UpdateConfigHandler(adapter))

    memory.RegisterRoutes(api, memSvc, secCfg)  // 新增

    return r
}
```

`cmd/console-api/main.go` 同步：在 task-3.2 jobs 装配后加 `memOpsStore := store.NewInMemoryMemoryOpsStore()` → `memSvc := memory.NewService(adapter, memOpsStore, hub)` → `NewRouter(..., memSvc)`。

> **R5 边界注**：本节扩展 `NewRouter` 签名同 task-2.1/2.2/3.1 同款理由（task-1.3 §10 明确"Phase 2-5+ 在骨架上挂载"），合规。

## 6. Acceptance Criteria

<!-- 模式 A：init 已基于 PRD 推导完整写出。用户 review 发现偏差直接改内容，无需删本注释。严禁混合写法。 -->

- [ ] **AC1** (PRD §Implementation Phases · Phase 5 验收): 可按 agent scope 浏览 memory item（对齐 `MemoryItem` must-have 字段）
- [ ] **AC2** (PRD §Implementation Phases · Phase 5 验收): 可 inspect memory source（source_type / source_ref）
- [ ] **AC3** (PRD §Implementation Phases · Phase 5 验收): 可 pin / deprecate / soft delete memory
- [ ] **AC4** (PRD §Implementation Phases · Phase 5 验收 / §Decisions Log D5): soft delete / deprecate 操作必须二次确认；v1.0 delete 默认语义为 soft delete，hard delete 须高级配置显式开启并再次确认
- [ ] **AC5** (PRD §Implementation Phases · Phase 5 验收 / §Decisions Log D3): memory operation record 持久化并带 `schema_version`；operation history 可见
- [ ] **AC6** (PRD §Decisions Log D5 / §Technical Risks R3): memory content preview 继承 Core redaction，受 preview 开关约束

## 7. SDD / BDD / TDD Traceability

| Acceptance Criterion | BDD Scenario | TDD Test | Integration / E2E Test | Verification | Status |
|---|---|---|---|---|---|
| AC1 | SCEN-5.1.1 | TEST-5.1.1 | - | unit-test | Done |
| AC2 | SCEN-5.1.2 | TEST-5.1.2 | - | unit-test | Done |
| AC3 | SCEN-5.1.3 | TEST-5.1.3 | - | unit-test | Done |
| AC4 | SCEN-5.1.4 | TEST-5.1.4 | - | unit-test | Done |
| AC5 | SCEN-5.1.5 | TEST-5.1.5 | - | unit-test | Done |
| AC6 | SCEN-5.1.6 | TEST-5.1.6 | - | unit-test | Done |

## 8. Risks

- **R3**（敏感数据泄露面，中·高）：memory content preview 继承 redaction + preview 默认可关 + readonly。
- **关联 Open Question**（Memory 治理数据策略）：soft delete 可恢复性 / hard delete 是否允许——Ready 前与 Core owner/安全相关方确认；本 task 默认仅 soft delete。
- **R1 / R4 / R7**：经 Contract v1；Mock 贴 `MemoryItem` must-have 字段；字段缺失优雅降级。

## 9. Verification Plan

- **Install**: bash tools/s2v-install.sh
- **Typecheck**: bash tools/s2v-typecheck.sh
- **Unit**: bash tools/s2v-unit-test.sh

> §9 仅列 adapter 已填实字段；占位字段按 init.md 步 8 §9 规则省略。

## 10. Completion Notes

- **完成日期**：2026-05-23
- **改动文件**：
  - 后端 console-api（13 文件）：
    - 新建 `internal/memory/` 包 4 文件：`service.go` / `handler.go` / `history.go` / `scope.go`
    - 新建 `internal/memory/memory_test.go`（TEST-5.1.1~5.1.6 + 1 ParseScope 共 8 套件 / ~22 子用例）
    - 新建 `internal/store/memory_ops.go`（MemoryOpsStore + InMemoryMemoryOpsStore + Record/List/GetByID + ErrMemoryOpNotFound + MemoryOpRecord + MemoryOpsFilter）
    - 新建 `internal/store/memory_ops_test.go`（5 套件 / 14 子用例）
    - 新建 `internal/store/migration/migrations/0003_memory_ops.up.sql` + `0003_memory_ops.down.sql`
    - 改 `internal/httpapi/router.go`（NewRouter 第五次扩 `memSvc *memory.Service` + memory.RegisterRoutes 装配 + doc comment 同步 + R5 边界注覆盖 task-3.2 "不再扩展" 约定）
    - 改 `internal/httpapi/router_test.go`（newTestRouter 注入 memSvc）
    - 改 `cmd/console-api/main.go`（顶部 task-5.1 § + 装配 memOpsStore + memSvc + 传 NewRouter）
  - 前端 console-web（14 文件）：
    - 新建 `lib/api/memory.ts`（MemoryItemSchema + listMemory/getMemory/pinMemory/deprecateMemory/softDeleteMemory，破坏性 mutation 自动注入 confirm:true）
    - 新建 `lib/api/memory.test.ts`（9 用例覆盖 Schema fail-closed + confirm 注入）
    - 新建 `lib/api/memory-ops.ts`（MemoryOperationSchema + listOperationHistory + OpsHistoryFilter）
    - 新建 `features/memory/` 3 页面 + 4 组件：`memory-list-page.tsx` / `memory-detail-page.tsx` / `memory-ops-history-page.tsx` + `components/memory-scope-filter.tsx` / `memory-list-item.tsx` / `memory-source-preview.tsx` / `operation-history-list.tsx`（复用 task-3.2 `features/workspace/components/confirm-dialog.tsx`）
    - 新建 `features/memory/` 3 测试文件（`memory-list-page.test.tsx` 2 用例 + `memory-detail-page.test.tsx` 6 用例 + `memory-ops-history-page.test.tsx` 3 用例）
    - 新建 `app/memory/page.tsx` + `app/memory/[id]/page.tsx` + `app/memory/ops-history/page.tsx` 3 路由 wrapper
    - 改 `app/memory-ops/page.tsx`（task-1.5 placeholder → redirect('/memory/ops-history') 保持 URL 兼容）
    - 改 `components/layout/sidebar.tsx`（加 Memory nav item 8 → 9 项）
    - 改 `components/layout/sidebar.test.tsx`（同步 9 项 expectations）
- **commit 列表**：
  - d0666db docs(spec): task-5.1 进入实施 (Status: Ready → In Progress)
  - bb6197f test(memory): 加 TEST-5.1.1~5.1.6 + Vitest 前端 5+ RED 覆盖 AC1-AC6 + §5.3 可编译骨架
  - 3d03654 feat(memory): 实现 Service 6 方法 + handler PreviewMiddleware 收敛 覆盖 AC1-AC6 全绿
  - （本 commit）docs(spec): 回填 task-5.1 §10 Completion Notes + Status → Done
- **§9 Verification 结果**：
  - install: PASS（`bash tools/s2v-install.sh` — go mod download + pnpm install 全绿）
  - typecheck: PASS（`bash tools/s2v-typecheck.sh` — go vet + tsc --noEmit 全过）
  - unit-test: PASS（`bash tools/s2v-unit-test.sh` — 后端全包 12 包绿；前端 Vitest 13 文件 / 43 项全绿；任务 1.x / 2.x / 3.x 无回归）
- **剩余风险 / 未做项**：
  - **hard delete v1.0 不实现**（spec §3 Out-of-Scope；env `CONSOLE_API_MEMORY_HARD_DELETE_ENABLED=true` 开启 + 再次 ConfirmMiddleware 留 v1.x）
  - **InMemoryMemoryOpsStore v1.0 fallback**（migration 0003 schema 已就位；切 pgxMemoryOpsStore 留 v1.x，同 task-3.1 InMemoryJobsStore 模式）
  - **bulk operations** 批量 pin/deprecate/soft-delete v1.x（v1.0 单 memory 单操作）
  - **memory item 历史 diff / 版本树** v1.x（v1.0 只看当前 + operation history 列表）
  - **真实 HTTP/gRPC Core Adapter** Phase 7 task-7.1（本 task 经 Mock Adapter 跑）
- **下游 task 影响**：
  - **phase-5 memory-ops**：本 task 是 phase 唯一 P0 task；主 agent 在主 repo 跑 phase-5 §6 端到端 smoke 全套 → Phase 5 Ready → Done（独立 chore PR 同 PR #44 chore/phase-3-done 模式）
  - **task-7.1 real Core Adapter**：必须实现 4 memory 方法（GetMemory / PinMemory / DeprecateMemory / SoftDeleteMemory）+ conformance test 覆盖 Mock 同款行为（无副作用 pin / 状态机 deprecate / soft_delete TTL）
  - **task-7.2 跨链路统计聚合**：本 task ListOperationHistory + schema_version='v1' 落地是 "核心用户完成 ≥ 1 种 memory 治理操作" 次要指标统计的数据基础
  - **task-1.4 store PG pool 暴露**：完成后 InMemoryMemoryOpsStore 切 pgxMemoryOpsStore（migration 0003 已就位）— v1.x 计划项
