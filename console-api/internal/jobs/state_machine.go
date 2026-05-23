// Package jobs 提供索引任务状态机 + 编排服务 + 后台 reconciler（task-3.1 §5.3）。
//
// D1（ADR-001）：jobs 经 coreadapter 唯一边界调 Core（adapter.{Trigger,Cancel,
// Get,ListActive}IndexJob），不绕过直连 Core 内部。
// D3（ADR-003）：IndexJob metadata 持久化经 PostgreSQL（v1.0 经 in-memory
// fallback —— InMemoryJobsStore；task-1.4 PG pool 暴露后切 pgxJobsStore v1.x）。
// D8（ADR-008）：经 contractv1.IndexJob must-have 字段；adapter 提供版本化契约。
// R5：Core 权威源 + reconcile + 心跳 TTL —— 见 reconcile.go。
package jobs

// IndexJobState 任务状态枚举（PRD §Implementation Phases · Phase 3 验收 5 个值）。
type IndexJobState string

const (
	StateQueued    IndexJobState = "queued"
	StateRunning   IndexJobState = "running"
	StateSucceeded IndexJobState = "succeeded"
	StateFailed    IndexJobState = "failed"
	StateCancelled IndexJobState = "cancelled"
)

// CanTransition 合法转移规则（spec §5.3）：
//   - queued → running / cancelled
//   - running → succeeded / failed / cancelled
//   - 终态 (succeeded / failed / cancelled) 任意 to 都返 false
func CanTransition(from, to IndexJobState) bool {
	switch from {
	case StateQueued:
		return to == StateRunning || to == StateCancelled
	case StateRunning:
		return to == StateSucceeded || to == StateFailed || to == StateCancelled
	case StateSucceeded, StateFailed, StateCancelled:
		// 终态不可再转
		return false
	}
	return false
}
