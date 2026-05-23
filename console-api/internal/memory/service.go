// task-5.1 §5.3 — Service 编排核心：6 方法（List / Get / Pin / Deprecate /
// SoftDelete / ListOperationHistory）。
//
// 设计要点：
//   - mutation 三方法（Pin / Deprecate / SoftDelete）通过 recordOp 私有 helper
//     共享 "落 MemoryOpRecord + publish memory_op_recorded 事件" 流程，降重；
//     每次 op 显式 SchemaVersion="v1"（D3）+ Actor 由 caller 注入（v1.0
//     = "console-local"）。
//   - 不重 author memory（违 D1）：service 只调 adapter 4 v3 方法 + 落 op record。
//   - content_preview 由 task-2.1 MaybeRedactPreview 在 handler 层清空（不在
//     service 层 enforce，避免污染单测/降低 service 关切 — 处理只读字段）。
package memory

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// schemaVersionV1 是 v1.0 落 MemoryOpRecord 时显式注入的 schema_version 值
// （D3 ADR / AC5；v1.x 迁移期改 const + migration ALTER 同步）。
const schemaVersionV1 = "v1"

// Service memory 治理编排服务（spec §5.3）。
type Service struct {
	adapter coreadapter.CoreAdapter
	store   store.MemoryOpsStore
	hub     *observability.Hub
	// nextID 是 InMemory v1.0 用于生成 MemoryOpRecord.ID 的单调计数（
	// fmt.Sprintf("memop-%d", n)）；切 PG 后改 UUID v7 + 单调时间戳。
	nextID int64
}

// NewService 建服务（注入 adapter / store / hub）。
func NewService(adapter coreadapter.CoreAdapter, opsStore store.MemoryOpsStore, hub *observability.Hub) *Service {
	return &Service{
		adapter: adapter,
		store:   opsStore,
		hub:     hub,
	}
}

// ListMemoryByScope 按 agent scope 列 memory（AC1）。
//   - 经 adapter.ListMemory(ctx, scope) 拿全量
//   - includeDeleted=false（默认）→ 隐藏 status="soft_deleted"
//   - 返字段对齐 contractv1.MemoryItem must-have（9 字段全 — Mock 提供完整）
//   - content_preview 由 MaybeRedactPreview 在 handler 层清空（service 不重复）
func (s *Service) ListMemoryByScope(ctx context.Context, scope contractv1.AgentScope, includeDeleted bool) ([]contractv1.MemoryItem, error) {
	all, err := s.adapter.ListMemory(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("adapter.ListMemory: %w", err)
	}
	if includeDeleted {
		return all, nil
	}
	out := make([]contractv1.MemoryItem, 0, len(all))
	for _, m := range all {
		if m.Status == "soft_deleted" {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

// GetMemory 详情（AC2，含 source_type / source_ref / content_preview / availability）。
//   - 经 adapter.GetMemory(ctx, memoryID)（adapter v3 新方法）
//   - content_preview 由 MaybeRedactPreview 在 handler 层清空
func (s *Service) GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error) {
	mem, err := s.adapter.GetMemory(ctx, memoryID)
	if err != nil {
		return contractv1.MemoryItem{}, fmt.Errorf("adapter.GetMemory: %w", err)
	}
	return mem, nil
}

// PinMemory 标记重要 memory（AC3，非破坏性 — handler 不挂 ConfirmMiddleware）。
//   - 经 adapter.PinMemory(ctx, memoryID)（Core 落 metadata.pinned=true）
//   - 落 MemoryOpRecord（op_type="pin"）+ publish memory_op_recorded
func (s *Service) PinMemory(ctx context.Context, memoryID, actor string) error {
	if err := s.adapter.PinMemory(ctx, memoryID); err != nil {
		return fmt.Errorf("adapter.PinMemory: %w", err)
	}
	return s.recordOp(ctx, memoryID, OpPin, actor, "memory pinned")
}

// DeprecateMemory 标记过期/污染 memory（AC3，破坏性 — handler 挂 ConfirmMiddleware）。
//   - 经 adapter.DeprecateMemory(ctx, memoryID)
//   - 落 MemoryOpRecord（op_type="deprecate"）+ publish memory_op_recorded
func (s *Service) DeprecateMemory(ctx context.Context, memoryID, actor string) error {
	if err := s.adapter.DeprecateMemory(ctx, memoryID); err != nil {
		return fmt.Errorf("adapter.DeprecateMemory: %w", err)
	}
	return s.recordOp(ctx, memoryID, OpDeprecate, actor, "memory deprecated")
}

// SoftDeleteMemory 软删除 memory（AC3，破坏性 — handler 挂 ConfirmMiddleware）。
//   - 经 adapter.SoftDeleteMemory(ctx, memoryID)（Core 落 status="soft_deleted"
//     + 30 天 TTL recoverable；TTL 由 Core / 后台清理 enforce）
//   - 落 MemoryOpRecord（op_type="soft_delete"）+ publish memory_op_recorded
//   - 不调 hard delete（spec §3 Out-of-Scope）
func (s *Service) SoftDeleteMemory(ctx context.Context, memoryID, actor string) error {
	if err := s.adapter.SoftDeleteMemory(ctx, memoryID); err != nil {
		return fmt.Errorf("adapter.SoftDeleteMemory: %w", err)
	}
	return s.recordOp(ctx, memoryID, OpSoftDelete, actor, "memory soft deleted")
}

// ListOperationHistory 列 operation records（AC5，按 memory_id / op_type / time
// window 过滤）。返字段对齐 MemoryOpRecord（service 层向 handler 暴露 store 内部
// record，handler 层再转 contractv1.MemoryOperation 暴露给前端）。
func (s *Service) ListOperationHistory(ctx context.Context, filter HistoryFilter) ([]store.MemoryOpRecord, error) {
	records, err := s.store.List(ctx, filter.toStoreFilter())
	if err != nil {
		return nil, fmt.Errorf("store.List: %w", err)
	}
	return records, nil
}

// recordOp 是 mutation 三方法共享的 "落 record + publish event" 私有 helper。
//   - 显式 SchemaVersion="v1"（D3）
//   - publish memory_op_recorded 事件（task-2.2 Hub.Publish，best-effort 非阻塞）
//   - 时间戳由 store 层默认 time.Now()（store.Record 内 IsZero 兜底）
//   - ID 单调计数：fmt.Sprintf("memop-%d", n)（v1.x 切 PG 改 UUID v7 + 单调 ts）
func (s *Service) recordOp(ctx context.Context, memoryID string, opType OpType, actor, message string) error {
	id := fmt.Sprintf("memop-%d", atomic.AddInt64(&s.nextID, 1))
	now := time.Now()
	rec := store.MemoryOpRecord{
		ID:            id,
		MemoryID:      memoryID,
		OpType:        string(opType),
		Actor:         actor,
		CreatedAt:     now,
		SchemaVersion: schemaVersionV1,
		Metadata:      map[string]any{},
	}
	if err := s.store.Record(ctx, rec); err != nil {
		return fmt.Errorf("store.Record: %w", err)
	}
	publishOpRecorded(s.hub, id, memoryID, string(opType), actor, message, now)
	return nil
}

// publishOpRecorded 推 memory_op_recorded 事件到 SSE Hub（best-effort；hub=nil
// 跳过，便于单测）。事件字段对齐 contractv1.ObservabilityEvent must-have。
func publishOpRecorded(hub *observability.Hub, opID, memoryID, opType, actor, message string, ts time.Time) {
	if hub == nil {
		return
	}
	hub.Publish(contractv1.ObservabilityEvent{
		EventID:   "evt-memop-" + opID,
		EventType: "memory_op_recorded",
		Severity:  "info",
		Source:    "memory",
		Message:   fmt.Sprintf("%s memory=%s op=%s actor=%s", message, memoryID, opType, actor),
		Timestamp: ts,
		TraceID:   nil,
		JobID:     nil,
		Availability: contractv1.FieldAvailability{
			Object: "ObservabilityEvent",
		},
	})
}

