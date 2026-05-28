// Package contractv1 是 ContextForge Core Integration Contract **v1** 的领域类型包
// （task-1.2 §5.2「Console 内部 domain 类型包」）。
//
// 设计约束：
//   - ADR-001 / D1：coreadapter 是 Console↔Core 唯一边界；本包只承载版本化契约
//     类型，绝不依赖真实 Core SDK / Core 内部包（仅 Go 标准库 encoding/json + time）。
//   - ADR-008 / D8：契约显式锚定 v1；破坏性变更走并存的 contractv2 包（adapter 层
//     吸收），v1 不被强制升级 —— 包名内嵌 v1 即此扩展点。
//   - R7 / PRD §字段分级：每个 struct 字段严格对齐 PRD §Technical Approach
//     「Contract v1 must-have 字段」单一事实源；must-have 字段缺失须经
//     FieldAvailability 显式表达，状态性可缺字段（如未完成任务的 finished_at）
//     用 *T 指针表达「不适用」而非静默零值。
package contractv1

import (
	"encoding/json"
	"time"
)

// ContractVersion 是契约的显式版本标识（task-1.2 AC5 / ADR-008 D8）。破坏性
// 变更引入并存的 contractv2 包，v1 调用方不被强制升级。
const ContractVersion = "v1"

// FieldAvailability 记录某个 Contract v1 对象实例中，adapter 实际提供了哪些
// must-have 字段。缺失的 must-have 字段被显式列出，调用方据此优雅降级（R7），
// 而非消费静默零值（task-1.2 AC4 / PRD §字段分级）。Mock Adapter 提供完整假
// 数据，故 Missing 恒为空；真实 Adapter（task-7.1）可据 Core 实际响应填充。
type FieldAvailability struct {
	// Object 是契约对象名，如 "Workspace"。
	Object string `json:"object"`
	// Missing 是 Core 未提供的 must-have 字段（snake_case 字段名）列表。
	Missing []string `json:"missing_must_have_fields"`
}

// Complete 报告该对象的全部 must-have 字段是否都已提供。
func (fa FieldAvailability) Complete() bool { return len(fa.Missing) == 0 }

// IsMissing 报告指定 must-have 字段是否缺失。
func (fa FieldAvailability) IsMissing(field string) bool {
	for _, m := range fa.Missing {
		if m == field {
			return true
		}
	}
	return false
}

// ---- Contract v1 must-have 对象（字段严格对齐 PRD §Technical Approach
//      「Contract v1 must-have 字段」单一事实源；config_snapshot / case_results
//      用 json.RawMessage 不绑死 Core 内部 schema，D1）。----

// WorkspaceCreate —— CreateWorkspace 入参（Phase 3 prereq v2 / SPEC-DRIFT D2）。
// 避免 Workspace 同时承担 "输出" 与 "输入" 语义。
type WorkspaceCreate struct {
	Name      string   `json:"name"`
	RootPath  string   `json:"root_path"`
	Allowlist []string `json:"allowlist,omitempty"`
	Denylist  []string `json:"denylist,omitempty"`
}

// Workspace —— PRD must-have：workspace_id/name/root_path/status/config_snapshot/
// created_at/updated_at。
type Workspace struct {
	WorkspaceID    string            `json:"workspace_id"`
	Name           string            `json:"name"`
	RootPath       string            `json:"root_path"`
	Status         string            `json:"status"`
	ConfigSnapshot json.RawMessage   `json:"config_snapshot"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	Availability   FieldAvailability `json:"field_availability"`
}

// IndexJob —— PRD must-have：job_id/workspace_id/trigger_source/status/stage/
// processed_files/total_files/failed_files/skipped_files/error_message/
// started_at/finished_at/last_heartbeat_at。状态性可缺字段用 *T（R7：未开始/
// 未完成/无心跳/无错误 ≠ 静默零值）。
type IndexJob struct {
	JobID           string            `json:"job_id"`
	WorkspaceID     string            `json:"workspace_id"`
	TriggerSource   string            `json:"trigger_source"`
	Status          string            `json:"status"`
	Stage           string            `json:"stage"`
	ProcessedFiles  int               `json:"processed_files"`
	TotalFiles      int               `json:"total_files"`
	FailedFiles     int               `json:"failed_files"`
	SkippedFiles    int               `json:"skipped_files"`
	ErrorMessage    *string           `json:"error_message"`
	StartedAt       *time.Time        `json:"started_at"`
	FinishedAt      *time.Time        `json:"finished_at"`
	LastHeartbeatAt *time.Time        `json:"last_heartbeat_at"`
	Availability    FieldAvailability `json:"field_availability"`
}

// SearchRequest —— PRD must-have：query/workspace_id/agent_scope/
// retrieval_method/top_k/config_snapshot。
type SearchRequest struct {
	Query           string            `json:"query"`
	WorkspaceID     string            `json:"workspace_id"`
	AgentScope      string            `json:"agent_scope"`
	RetrievalMethod string            `json:"retrieval_method"`
	TopK            int               `json:"top_k"`
	ConfigSnapshot  json.RawMessage   `json:"config_snapshot"`
	Availability    FieldAvailability `json:"field_availability"`
}

// SearchResult —— PRD must-have：result_id/query_id/workspace_id/
// source_file_path/source_file_type/chunk_id/chunk_text_preview/line_start/
// line_end/score/rank_before_rerank/rank_after_rerank/retrieval_method/reason/
// citation（citation 内联 Citation 对象，覆盖其 must-have）。rank_after_rerank
// 用 *int（R7：未 rerank ≠ rank 0）。
type SearchResult struct {
	ResultID         string            `json:"result_id"`
	QueryID          string            `json:"query_id"`
	WorkspaceID      string            `json:"workspace_id"`
	SourceFilePath   string            `json:"source_file_path"`
	SourceFileType   string            `json:"source_file_type"`
	ChunkID          string            `json:"chunk_id"`
	ChunkTextPreview string            `json:"chunk_text_preview"`
	LineStart        int               `json:"line_start"`
	LineEnd          int               `json:"line_end"`
	Score            float64           `json:"score"`
	RankBeforeRerank int               `json:"rank_before_rerank"`
	RankAfterRerank  *int              `json:"rank_after_rerank"`
	RetrievalMethod  string            `json:"retrieval_method"`
	Reason           string            `json:"reason"`
	Citation         Citation          `json:"citation"`
	Availability     FieldAvailability `json:"field_availability"`
}

// RetrievalTrace —— PRD must-have：trace_id/query/expanded_query/
// candidate_generation_steps/lexical_candidates_count/vector_candidates_count/
// rerank_steps/scope_filter_result/final_context_count。expanded_query 用
// *string（R7：未做 query 扩展 ≠ 空串）。steps 列表的子 schema 由契约后续细化，
// 此处用可读字符串，不绑死 Core 内部表示（D1）。
type RetrievalTrace struct {
	TraceID                  string            `json:"trace_id"`
	Query                    string            `json:"query"`
	ExpandedQuery            *string           `json:"expanded_query"`
	CandidateGenerationSteps []string          `json:"candidate_generation_steps"`
	LexicalCandidatesCount   int               `json:"lexical_candidates_count"`
	VectorCandidatesCount    int               `json:"vector_candidates_count"`
	RerankSteps              []string          `json:"rerank_steps"`
	ScopeFilterResult        string            `json:"scope_filter_result"`
	FinalContextCount        int               `json:"final_context_count"`
	Availability             FieldAvailability `json:"field_availability"`
}

// SourceChunk —— PRD must-have：chunk_id/workspace_id/source_file_path/
// line_start/line_end/chunk_text_preview/chunk_offset_start/chunk_offset_end/
// redaction_status。
type SourceChunk struct {
	ChunkID          string            `json:"chunk_id"`
	WorkspaceID      string            `json:"workspace_id"`
	SourceFilePath   string            `json:"source_file_path"`
	LineStart        int               `json:"line_start"`
	LineEnd          int               `json:"line_end"`
	ChunkTextPreview string            `json:"chunk_text_preview"`
	ChunkOffsetStart int               `json:"chunk_offset_start"`
	ChunkOffsetEnd   int               `json:"chunk_offset_end"`
	RedactionStatus  string            `json:"redaction_status"`
	Availability     FieldAvailability `json:"field_availability"`
}

// Citation —— PRD must-have：citation_id/source_file_path/chunk_id/line_start/
// line_end/confidence。
type Citation struct {
	CitationID     string            `json:"citation_id"`
	SourceFilePath string            `json:"source_file_path"`
	ChunkID        string            `json:"chunk_id"`
	LineStart      int               `json:"line_start"`
	LineEnd        int               `json:"line_end"`
	Confidence     float64           `json:"confidence"`
	Availability   FieldAvailability `json:"field_availability"`
}

// MemoryItem —— PRD must-have：memory_id/agent_scope/content_preview/
// source_type/source_ref/created_at/updated_at/hit_count/status。
type MemoryItem struct {
	MemoryID       string            `json:"memory_id"`
	AgentScope     string            `json:"agent_scope"`
	ContentPreview string            `json:"content_preview"`
	SourceType     string            `json:"source_type"`
	SourceRef      string            `json:"source_ref"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	HitCount       int               `json:"hit_count"`
	Status         string            `json:"status"`
	// IsPinned —— ADR-022 D1 add-only：ContextForge v0.10+ 真正落字段；v0.9 及更早
	// 响应缺 key 时 Go JSON unmarshal 自动 fallback 到 bool 零值 false（兼容路径核心）。
	// 类型固定 bool（非 *bool）：Memory pin 状态永远有值，缺省 false；指针 omitempty
	// 会让 UI 渲染歧义。Pin RPC 行为不变（POST /v1/memory/{id}/pin），本字段仅供
	// 读路径排序 / icon 渲染消费，前置 v0.10 ship 后 UI 才会启用对应 feature。
	IsPinned     bool              `json:"is_pinned"`
	Availability FieldAvailability `json:"field_availability"`
}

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

// EvalRun —— PRD must-have：eval_run_id/workspace_id/status/config_snapshot/
// started_at/finished_at/metrics/case_results/schema_version。finished_at 用
// *time.Time（R7：运行中 ≠ 零时间）；case_results 改 []CaseResult（task-6.1 v5
// 显式 typed，前端 Zod schema 镜像；之前 json.RawMessage 不绑死 Core 内部用例
// schema 已不再适用）。
// Status: running / succeeded / failed / cancelled（task-6.1 v5 prereq 新增）。
type EvalRun struct {
	EvalRunID      string             `json:"eval_run_id"`
	WorkspaceID    string             `json:"workspace_id"`
	Status         string             `json:"status"` // running / succeeded / failed / cancelled
	ConfigSnapshot json.RawMessage    `json:"config_snapshot"`
	StartedAt      time.Time          `json:"started_at"`
	FinishedAt     *time.Time         `json:"finished_at"`
	Metrics        map[string]float64 `json:"metrics"`
	CaseResults    []CaseResult       `json:"case_results"`
	SchemaVersion  string             `json:"schema_version"`
	Availability   FieldAvailability  `json:"field_availability"`
}

// EvalRunCreate —— TriggerEvalRun 入参（task-6.1 v5 prereq / SPEC-DRIFT D2 同
// WorkspaceCreate / MemoryOperation 模式）。
type EvalRunCreate struct {
	WorkspaceID    string         `json:"workspace_id"`
	ConfigSnapshot map[string]any `json:"config_snapshot"`
	DatasetRef     string         `json:"dataset_ref,omitempty"` // optional Core 侧 dataset 引用
}

// CaseResult —— EvalRun.case_results 元素（task-6.1 v5 typed；PRD §Technical
// Approach EvalRun must-have 字段下层）。
type CaseResult struct {
	CaseID         string   `json:"case_id"`
	Query          string   `json:"query"`
	ExpectedChunks []string `json:"expected_chunks"`
	ActualChunks   []string `json:"actual_chunks"`
	Score          float64  `json:"score"`
	Passed         bool     `json:"passed"`
}

// ObservabilityEvent —— PRD must-have：event_id/event_type/severity/source/
// message/timestamp/trace_id/job_id。trace_id/job_id 用 *string（R7：事件未
// 关联 trace/job ≠ 空串）。
type ObservabilityEvent struct {
	EventID      string            `json:"event_id"`
	EventType    string            `json:"event_type"`
	Severity     string            `json:"severity"`
	Source       string            `json:"source"`
	Message      string            `json:"message"`
	Timestamp    time.Time         `json:"timestamp"`
	TraceID      *string           `json:"trace_id"`
	JobID        *string           `json:"job_id"`
	Availability FieldAvailability `json:"field_availability"`
}

// AgentScope 是 ListMemory 的作用域过滤入参（task-1.2 §3 +2 对象之一；PRD 未
// 枚举子字段，按 MemoryOps「按 agent scope 浏览」语义最小建模，不绑死 Core）。
type AgentScope struct {
	AgentID   string `json:"agent_id"`
	Scope     string `json:"scope"`     // 如 "session" / "project" / "global"
	Namespace string `json:"namespace"` // 可选分组键
}

// CoreHealth 聚合 Core 连接健康与契约诊断（task-1.2 §3 +2 对象之一）。字段按
// PRD Phase 2 验收「连接状态 / 最近成功连接时间 / 错误原因」+ AC4/AC5 建模。
// last_connected_at / error_reason 用 *T（R7：从未连接 / 无错误 ≠ 零值）。
//
// v0.8 ADR-020：?detailed=true 时附 Components map（5 链路细分）+ TotalLatencyMs；
// 用 omitempty 不破坏 v0.7.x 客户端（默认不带 query 时这两个字段不出现）。
type CoreHealth struct {
	Status string `json:"status"` // "healthy" / "degraded" / "unreachable"
	// ContractVersion 在健康/诊断面暴露契约版本（AC5）。
	ContractVersion string     `json:"contract_version"`
	LastConnectedAt *time.Time `json:"last_connected_at"`
	ErrorReason     *string    `json:"error_reason"`
	// MissingMustHaveFields 汇总各对象缺失的 must-have 字段，供诊断页提示
	// "Core 未提供必需字段"（AC4 / R7 / PRD §字段分级）。
	MissingMustHaveFields []FieldAvailability `json:"missing_must_have_fields"`
	// Components — ContextForge v0.8 P2 #7 ADR-020：?detailed=true 才返。
	// 5 个 key: db/index/embed/retriever/eval；caller 用 nil-check 决定是否渲染细分 UI。
	Components map[string]ComponentHealth `json:"components,omitempty"`
	// TotalLatencyMs — detailed scan 总耗时（≤ 500ms by ADR-020；UI poll ≥ 30s）。
	TotalLatencyMs *int64 `json:"total_latency_ms,omitempty"`
}

// HasMissingMustHaveFields 报告是否存在任一 Core 未提供的 must-have 字段。
func (h CoreHealth) HasMissingMustHaveFields() bool {
	return len(h.MissingMustHaveFields) > 0
}

// ComponentHealth — ContextForge v0.8 P2 #7 GET /v1/health?detailed=true 元素 (ADR-020)。
// 5 链路 (db/index/embed/retriever/eval) 各一份。聚合：任一 unreachable → overall
// unreachable (HTTP 503)；任一 degraded → overall degraded (HTTP 200)。
type ComponentHealth struct {
	Name        string  `json:"name"`
	Status      string  `json:"status"` // "healthy" / "degraded" / "unreachable"
	LatencyMs   *int64  `json:"latency_ms,omitempty"`
	ErrorReason *string `json:"error_reason,omitempty"`
}

// ChunksStats — ContextForge v0.8 P1 #3 GET /v1/stats/chunks 返值（Console Dashboard
// "已索引块" KPI 真接）。?workspace_id=<id> optional；MemStore fallback 返 {0, 0}。
type ChunksStats struct {
	Total      int64 `json:"total"`
	TodayDelta int64 `json:"today_delta"`
}

// QueryRecord — ContextForge v0.8 P1 #5 GET /v1/queries 列表元素（Console Dashboard
// "最近搜索查询" panel 真接）。Source: in-memory TraceStore，daemon restart 失。
type QueryRecord struct {
	QueryID     string `json:"query_id"`
	Query       string `json:"query"`
	TsUnix      int64  `json:"ts_unix"`
	WorkspaceID string `json:"workspace_id"`
}

// ListEvalRunsFilter — ContextForge v0.8 P1 #4 GET /v1/eval-runs 入参。
// 空字符串 = 不约束；Limit default 50 / max 200（adapter 层 clamp）。
type ListEvalRunsFilter struct {
	WorkspaceID string
	Status      string
	Limit       int
}
