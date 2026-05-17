// Package contractv1 是 ContextForge Core Integration Contract **v1** 的领域类型包
// （task-1.2 §5.2「Console 内部 domain 类型包」）。
//
// 设计约束：
//   - ADR-001 / D1：coreadapter 是 Console↔Core 唯一边界；本包只承载版本化契约
//     类型，绝不依赖真实 Core SDK / Core 内部包（仅 Go 标准库）。
//   - ADR-008 / D8：契约显式锚定 v1；破坏性变更走并存的 contractv2 包（adapter 层
//     吸收），v1 不被强制升级 —— 包名内嵌 v1 即此扩展点。
//   - R7 / §字段分级：must-have 字段缺失须可显式表达（FieldAvailability），不得静默零值。
//
// >>> RED 骨架：领域 struct 暂为空、ContractVersion 占位、FieldAvailability 行为
//     故意错误，使 TEST-1.2.1~1.2.5 因断言失败而红（非编译失败）。GREEN 阶段填实。
package contractv1

// ContractVersion 是契约的显式版本标识（task-1.2 AC5 / ADR-008 D8）。
// RED 占位值；GREEN 设为 "v1"。
const ContractVersion = "v0-UNIMPLEMENTED"

// FieldAvailability 记录某个 Contract v1 对象实例中，adapter 实际提供了哪些
// must-have 字段。缺失的 must-have 字段被显式列出，调用方据此优雅降级（R7），
// 而非消费静默零值（task-1.2 AC4 / PRD §字段分级）。
type FieldAvailability struct {
	// Object 是契约对象名，如 "Workspace"。
	Object string `json:"object"`
	// Missing 是 Core 未提供的 must-have 字段（snake_case 字段名）列表。
	Missing []string `json:"missing_must_have_fields"`
}

// Complete 报告该对象的全部 must-have 字段是否都已提供。
// RED：恒返回 true（错误）；GREEN：len(Missing)==0。
func (fa FieldAvailability) Complete() bool { return true }

// IsMissing 报告指定 must-have 字段是否缺失。
// RED：恒返回 false（错误）；GREEN：在 Missing 中查找。
func (fa FieldAvailability) IsMissing(field string) bool { return false }

// ---- Contract v1 must-have 对象（PRD §Technical Approach「Contract v1 must-have
//      字段」单一事实源）。RED 骨架为空 struct，GREEN 按 PRD 字段表填实。----

type Workspace struct{}          // PRD: workspace_id/name/root_path/status/config_snapshot/created_at/updated_at
type IndexJob struct{}           // PRD: job_id/workspace_id/trigger_source/status/stage/processed_files/total_files/failed_files/skipped_files/error_message/started_at/finished_at/last_heartbeat_at
type SearchRequest struct{}      // PRD: query/workspace_id/agent_scope/retrieval_method/top_k/config_snapshot
type SearchResult struct{}       // PRD: result_id/query_id/workspace_id/source_file_path/source_file_type/chunk_id/chunk_text_preview/line_start/line_end/score/rank_before_rerank/rank_after_rerank/retrieval_method/reason/citation
type RetrievalTrace struct{}     // PRD: trace_id/query/expanded_query/candidate_generation_steps/lexical_candidates_count/vector_candidates_count/rerank_steps/scope_filter_result/final_context_count
type SourceChunk struct{}        // PRD: chunk_id/workspace_id/source_file_path/line_start/line_end/chunk_text_preview/chunk_offset_start/chunk_offset_end/redaction_status
type Citation struct{}           // PRD: citation_id/source_file_path/chunk_id/line_start/line_end/confidence
type MemoryItem struct{}         // PRD: memory_id/agent_scope/content_preview/source_type/source_ref/created_at/updated_at/hit_count/status
type EvalRun struct{}            // PRD: eval_run_id/workspace_id/config_snapshot/started_at/finished_at/metrics/case_results/schema_version
type ObservabilityEvent struct{} // PRD: event_id/event_type/severity/source/message/timestamp/trace_id/job_id

// AgentScope 是 ListMemory 的作用域过滤入参（task-1.2 §3 +2 对象之一；PRD 未枚举
// 子字段，按 MemoryOps「按 scope 浏览」语义最小建模）。
type AgentScope struct{}

// CoreHealth 聚合 Core 连接健康与契约诊断（task-1.2 §3 +2 对象之一；PRD 未枚举
// 子字段，按 Phase 2 验收「连接状态/最近成功连接时间/错误原因」+ AC4/AC5 建模）。
type CoreHealth struct {
	// ContractVersion 在健康/诊断面暴露契约版本（AC5）。
	ContractVersion string `json:"contract_version"`
	// MissingMustHaveFields 汇总各对象缺失的 must-have 字段，供诊断页提示
	// "Core 未提供必需字段"（AC4 / R7 / PRD §字段分级）。
	MissingMustHaveFields []FieldAvailability `json:"missing_must_have_fields"`
}

// HasMissingMustHaveFields 报告是否存在任一 Core 未提供的 must-have 字段。
// RED：恒返回 false（错误）；GREEN：len(MissingMustHaveFields)>0。
func (h CoreHealth) HasMissingMustHaveFields() bool { return false }
