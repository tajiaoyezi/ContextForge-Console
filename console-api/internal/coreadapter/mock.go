package coreadapter

import (
	"context"
	"errors"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// 编译期断言：MockAdapter 必须满足唯一边界接口 CoreAdapter（AC3 —— Mock 只能
// 作为 CoreAdapter 被消费，无旁路）。
var _ CoreAdapter = (*MockAdapter)(nil)

// errUnimplemented 是 RED 骨架的刻意错值：使 TEST-1.2.2/1.2.3/1.2.4/1.2.5 因
// 「期望 err==nil 却拿到非 nil」断言失败而红（非编译失败、非附带 panic，
// 满足 full-standard §2.5.1 净断言型 RED）。GREEN 阶段删除并填实确定性假数据。
var errUnimplemented = errors.New("coreadapter: MockAdapter unimplemented (RED skeleton)")

// MockAdapter 是 D6/D8 的 Core 替身：返回符合 Contract v1 schema 的**确定性**
// 假数据，供 Phase 3-6 在无真实 Core 时并行开发与 task-7.1 conformance 对照。
type MockAdapter struct{}

// NewMockAdapter 构造 Mock Adapter。
func NewMockAdapter() *MockAdapter { return &MockAdapter{} }

func (m *MockAdapter) ContractVersion() string { return contractv1.ContractVersion }

func (m *MockAdapter) GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error) {
	return contractv1.Workspace{}, errUnimplemented
}

func (m *MockAdapter) ListWorkspaces(ctx context.Context) ([]contractv1.Workspace, error) {
	return nil, errUnimplemented
}

func (m *MockAdapter) GetIndexJob(ctx context.Context, id string) (contractv1.IndexJob, error) {
	return contractv1.IndexJob{}, errUnimplemented
}

func (m *MockAdapter) Search(ctx context.Context, req contractv1.SearchRequest) (contractv1.SearchResult, contractv1.RetrievalTrace, error) {
	return contractv1.SearchResult{}, contractv1.RetrievalTrace{}, errUnimplemented
}

func (m *MockAdapter) GetSourceChunk(ctx context.Context, id string) (contractv1.SourceChunk, error) {
	return contractv1.SourceChunk{}, errUnimplemented
}

func (m *MockAdapter) ListMemory(ctx context.Context, scope contractv1.AgentScope) ([]contractv1.MemoryItem, error) {
	return nil, errUnimplemented
}

func (m *MockAdapter) GetEvalRun(ctx context.Context, id string) (contractv1.EvalRun, error) {
	return contractv1.EvalRun{}, errUnimplemented
}

func (m *MockAdapter) StreamObservability(ctx context.Context) (<-chan contractv1.ObservabilityEvent, error) {
	return nil, errUnimplemented
}

func (m *MockAdapter) Health(ctx context.Context) (contractv1.CoreHealth, error) {
	return contractv1.CoreHealth{}, errUnimplemented
}
