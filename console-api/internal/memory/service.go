// task-5.1 §5.3 — Service 编排核心：6 方法（List / Get / Pin / Deprecate /
// SoftDelete / ListOperationHistory）。
//
// RED 骨架：本文件为可编译骨架（测试运行不阻塞编译）；GREEN commit 填实业务
// 实现 + 覆盖 AC1-AC6（参 spec §5.3 函数签名 + §6 AC + §3 Scope）。
package memory

import (
	"context"
	"errors"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// errRedStub RED 骨架兜底错误（GREEN commit 全部移除）。
var errRedStub = errors.New("memory.Service: not implemented (RED stub)")

// Service memory 治理编排服务（spec §5.3）。
type Service struct {
	adapter coreadapter.CoreAdapter
	store   store.MemoryOpsStore
	hub     *observability.Hub
}

// NewService 建服务（注入 adapter / store / hub）。
func NewService(adapter coreadapter.CoreAdapter, opsStore store.MemoryOpsStore, hub *observability.Hub) *Service {
	return &Service{
		adapter: adapter,
		store:   opsStore,
		hub:     hub,
	}
}

// ListMemoryByScope RED stub — GREEN commit 实施 spec §5.3 ListMemoryByScope。
func (s *Service) ListMemoryByScope(ctx context.Context, scope contractv1.AgentScope, includeDeleted bool) ([]contractv1.MemoryItem, error) {
	return nil, errRedStub
}

// GetMemory RED stub。
func (s *Service) GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error) {
	return contractv1.MemoryItem{}, errRedStub
}

// PinMemory RED stub。
func (s *Service) PinMemory(ctx context.Context, memoryID, actor string) error {
	return errRedStub
}

// DeprecateMemory RED stub。
func (s *Service) DeprecateMemory(ctx context.Context, memoryID, actor string) error {
	return errRedStub
}

// SoftDeleteMemory RED stub。
func (s *Service) SoftDeleteMemory(ctx context.Context, memoryID, actor string) error {
	return errRedStub
}

// ListOperationHistory RED stub。
func (s *Service) ListOperationHistory(ctx context.Context, filter HistoryFilter) ([]store.MemoryOpRecord, error) {
	return nil, errRedStub
}
