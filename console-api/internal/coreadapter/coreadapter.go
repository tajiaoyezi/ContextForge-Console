// Package coreadapter 是 Console↔Core 的**唯一边界**（ADR-001 / D1）。
//
// 所有 Core 操作只经版本化 Core Integration Contract v1 + 本包暴露的 CoreAdapter
// 接口；feature 模块（jobs/search/memory/eval/observability）只 import 本包与
// contractv1，禁止也无法绕过 adapter 直连 Core 内部存储或未版本化 API
// （task-1.2 §4 / AC3）。本包仅依赖 Go 标准库 + contractv1，不引入真实 Core SDK
// （task-1.2 §5.2 / D1）—— 该不变量由 TEST-1.2.3 import 扫描机械守门。
//
// v1.0 形态：Mock Adapter（本 task，Phase 3-6 无真实 Core 时的并行开发替身 +
// task-7.1 conformance 金标准）；真实 HTTP / gRPC / CLI Adapter 见 task-7.1。
package coreadapter

import (
	"context"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// CoreAdapter 是 Contract v1 的单一边界接口。返回的每个 struct 字段严格对齐 PRD
// §Technical Approach「Contract v1 must-have 字段」；must-have 字段缺失经
// contractv1.FieldAvailability 显式表达，不得静默零值（task-1.2 §5.3 / AC4 / R7）。
type CoreAdapter interface {
	// ContractVersion 返回适配器实现的契约版本（AC5 / ADR-008 D8）。
	ContractVersion() string

	// GetWorkspace / ListWorkspaces —— Workspace must-have 字段（AC1）。
	GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error)
	ListWorkspaces(ctx context.Context) ([]contractv1.Workspace, error)

	// GetIndexJob —— IndexJob must-have 字段（AC1）。
	GetIndexJob(ctx context.Context, id string) (contractv1.IndexJob, error)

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

	// Search —— SearchRequest 入参；SearchResult（含嵌套 Citation must-have）+
	// RetrievalTrace 出参，均覆盖各自 must-have 字段（AC1）。
	Search(ctx context.Context, req contractv1.SearchRequest) (contractv1.SearchResult, contractv1.RetrievalTrace, error)

	// Search trace 操作（Phase 4 task-4.2 search-lab trace viewer 调；v4 prereq；
	// task-4.2 §5.3 自决变通 — adapter 扩同 PR 合入而非独立 chore PR；审计 SPEC-DRIFT
	// 自决 B + commit）。
	//
	// GetRetrievalTrace 拿单 query 完整 RetrievalTrace（含 candidate_generation_steps
	// / rerank_steps / scope_filter_result 全部 must-have 字段）。
	//   - queryID 不存在 → 真实 Adapter (task-7.1) 返 ErrTraceNotFound；v1.0 Mock
	//     返确定性数据不区分 queryID（始终成功）
	GetRetrievalTrace(ctx context.Context, queryID string) (contractv1.RetrievalTrace, error)

	// GetSourceChunk —— SourceChunk must-have 字段（AC1）。SourceChunk 不内联在
	// SearchResult（PRD SearchResult 仅含 chunk_id），故经唯一边界单独取（D1：
	// feature 经此取 chunk，不直读 Core 内部存储）；精确签名由实施按 §5.3
	// 「精确签名由 claude-1 落地（AC1 覆盖全部 10 对象）」落地。
	GetSourceChunk(ctx context.Context, id string) (contractv1.SourceChunk, error)

	// ListMemory —— AgentScope 入参；MemoryItem must-have 字段（AC1）。
	ListMemory(ctx context.Context, scope contractv1.AgentScope) ([]contractv1.MemoryItem, error)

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

	// GetEvalRun —— EvalRun must-have 字段（AC1）。
	GetEvalRun(ctx context.Context, id string) (contractv1.EvalRun, error)

	// Eval 操作（Phase 6 task-6.1 eval 调；v5 prereq）。
	//
	// TriggerEvalRun 触发新 eval run（Status="running"；Core 接受后返回，progress
	// 经 GetEvalRun 轮询）。req 含 workspace_id / config_snapshot / 可选 dataset_ref；
	// 返回新建的 EvalRun 完整对象（must-have 字段全；metrics 此时为空 map，
	// case_results 为空 slice）。
	TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error)

	// StreamObservability —— ObservabilityEvent must-have 字段（AC1）。
	StreamObservability(ctx context.Context) (<-chan contractv1.ObservabilityEvent, error)

	// Health —— CoreHealth；为 R7 优雅降级 + 健康检查提示留契约位（AC4）。
	Health(ctx context.Context) (contractv1.CoreHealth, error)

	// ────────── ContextForge v0.8 add-only endpoints (Phase 8) ──────────

	// GetChunkStats —— v0.8 P1 #3 GET /v1/stats/chunks (Dashboard "已索引块" KPI)。
	// workspaceID 空 = 跨 workspace 聚合；MemStore fallback 返 {0, 0} 不 503。
	GetChunkStats(ctx context.Context, workspaceID string) (contractv1.ChunksStats, error)

	// ListEvalRuns —— v0.8 P1 #4 GET /v1/eval-runs (Dashboard "最近评测" + "召回趋势")。
	// 空 filter 字段 = 不约束；Limit default 50 / max 200 由 server 端 clamp。
	// Sort: started_at DESC（最近优先）。
	ListEvalRuns(ctx context.Context, filter contractv1.ListEvalRunsFilter) ([]contractv1.EvalRun, error)

	// ListQueries —— v0.8 P1 #5 GET /v1/queries (Dashboard "最近搜索查询")。
	// limit default 20 / max 100；Source: in-memory TraceStore（daemon restart 丢）；
	// Sort: insertion order DESC。
	ListQueries(ctx context.Context, limit int) ([]contractv1.QueryRecord, error)

	// GetDetailedHealth —— v0.8 P2 #7 GET /v1/health?detailed=true (ADR-020)。
	// 返 CoreHealth.Components (5 链路 ComponentHealth) + TotalLatencyMs。
	// 默认 Health() 不带 query 仍是 binary 视图；本方法 opt-in detailed 视图。
	GetDetailedHealth(ctx context.Context) (contractv1.CoreHealth, error)
}
