package coreadapter

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// 编译期断言：MockAdapter 必须满足唯一边界接口 CoreAdapter（AC3 —— Mock 只能
// 作为 CoreAdapter 被消费，无旁路）。
var _ CoreAdapter = (*MockAdapter)(nil)

// MockAdapter 是 ADR-006 D6 / ADR-008 D8 的 Core 替身：返回符合 Contract v1
// schema 的**确定性**假数据（同输入恒等输出），供 Phase 3-6 在无真实 Core 时
// 并行开发，并作 task-7.1 conformance 的金标准对照。提供完整 must-have 字段，
// 故每个对象 FieldAvailability 均 Complete（无缺失）。
type MockAdapter struct {
	mu         sync.RWMutex
	nextID     int64
	evalRunSeq int64 // task-6.1 v5 prereq：TriggerEvalRun 唯一 ID 单调计数
	jobs       map[string]contractv1.IndexJob
	workspaces map[string]contractv1.Workspace
	memories   map[string]contractv1.MemoryItem

	// task-3.3 (issue #43)：job_progress 模拟注入（经 SetProgressPublisher 设置）。
	// progressPub nil → 不模拟（向后兼容）。progressCtx 是应用级 ctx（非 per-request）。
	progressPub      EventPublisher
	progressCtx      context.Context
	progressInterval time.Duration
}

// NewMockAdapter 构造 Mock Adapter。
func NewMockAdapter() *MockAdapter {
	return &MockAdapter{
		jobs:       map[string]contractv1.IndexJob{},
		workspaces: map[string]contractv1.Workspace{},
		memories:   map[string]contractv1.MemoryItem{},
	}
}

// mockTime 是固定基准时间，保证假数据跨调用确定（AC2）。
var mockTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func strPtr(s string) *string        { return &s }
func intPtr(i int) *int              { return &i }
func timePtr(t time.Time) *time.Time { return &t }

// complete 返回某对象的「全 must-have 字段齐备」可用性标记。
func complete(object string) contractv1.FieldAvailability {
	return contractv1.FieldAvailability{Object: object}
}

func (m *MockAdapter) ContractVersion() string { return contractv1.ContractVersion }

func (m *MockAdapter) GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error) {
	return contractv1.Workspace{
		WorkspaceID:    id,
		Name:           "mock-workspace",
		RootPath:       "/mock/workspace",
		Status:         "connected",
		ConfigSnapshot: json.RawMessage(`{"indexing":"default"}`),
		CreatedAt:      mockTime,
		UpdatedAt:      mockTime,
		Availability:   complete("Workspace"),
	}, nil
}

func (m *MockAdapter) ListWorkspaces(ctx context.Context) ([]contractv1.Workspace, error) {
	a, _ := m.GetWorkspace(ctx, "ws-mock-1")
	b, _ := m.GetWorkspace(ctx, "ws-mock-2")
	b.Name = "mock-workspace-2"
	return []contractv1.Workspace{a, b}, nil
}

func (m *MockAdapter) GetIndexJob(ctx context.Context, id string) (contractv1.IndexJob, error) {
	m.mu.RLock()
	if job, ok := m.jobs[id]; ok {
		m.mu.RUnlock()
		return job, nil
	}
	m.mu.RUnlock()
	return contractv1.IndexJob{
		JobID:           id,
		WorkspaceID:     "ws-mock-1",
		TriggerSource:   "console-ui",
		Status:          "succeeded",
		Stage:           "index",
		ProcessedFiles:  120,
		TotalFiles:      120,
		FailedFiles:     0,
		SkippedFiles:    3,
		ErrorMessage:    nil, // 无错误：R7 显式 nil 而非空串
		StartedAt:       timePtr(mockTime),
		FinishedAt:      timePtr(mockTime.Add(2 * time.Minute)),
		LastHeartbeatAt: timePtr(mockTime.Add(2 * time.Minute)),
		Availability:    complete("IndexJob"),
	}, nil
}

func (m *MockAdapter) Search(ctx context.Context, req contractv1.SearchRequest) (contractv1.SearchResult, contractv1.RetrievalTrace, error) {
	result := contractv1.SearchResult{
		ResultID:         "res-mock-1",
		QueryID:          "q-mock-1",
		WorkspaceID:      "ws-mock-1",
		SourceFilePath:   "src/main.go",
		SourceFileType:   "go",
		ChunkID:          "chunk-mock-1",
		ChunkTextPreview: "func main() { ... }",
		LineStart:        10,
		LineEnd:          24,
		Score:            0.87,
		RankBeforeRerank: 3,
		RankAfterRerank:  intPtr(1),
		RetrievalMethod:  "hybrid",
		Reason:           "lexical+vector match on query terms",
		Citation: contractv1.Citation{
			CitationID:     "cite-mock-1",
			SourceFilePath: "src/main.go",
			ChunkID:        "chunk-mock-1",
			LineStart:      10,
			LineEnd:        24,
			Confidence:     0.91,
			Availability:   complete("Citation"),
		},
		Availability: complete("SearchResult"),
	}
	trace := contractv1.RetrievalTrace{
		TraceID:                  "trace-mock-1",
		Query:                    "mock query",
		ExpandedQuery:            strPtr("mock query expanded"),
		CandidateGenerationSteps: []string{"lexical-bm25", "vector-ann"},
		LexicalCandidatesCount:   42,
		VectorCandidatesCount:    58,
		RerankSteps:              []string{"cross-encoder-rerank"},
		ScopeFilterResult:        "scope=global kept 100/100",
		FinalContextCount:        8,
		Availability:             complete("RetrievalTrace"),
	}
	return result, trace, nil
}

func (m *MockAdapter) GetSourceChunk(ctx context.Context, id string) (contractv1.SourceChunk, error) {
	return contractv1.SourceChunk{
		ChunkID:          id,
		WorkspaceID:      "ws-mock-1",
		SourceFilePath:   "src/main.go",
		LineStart:        10,
		LineEnd:          24,
		ChunkTextPreview: "func main() { ... }",
		ChunkOffsetStart: 256,
		ChunkOffsetEnd:   512,
		RedactionStatus:  "none",
		Availability:     complete("SourceChunk"),
	}, nil
}

func (m *MockAdapter) ListMemory(ctx context.Context, scope contractv1.AgentScope) ([]contractv1.MemoryItem, error) {
	m.mu.Lock()
	m.ensureMemoryStateLocked()
	// 确定性返：按 mem-mock-1 / mem-mock-2 顺序（与 v2 行为一致；TEST-1.2.2 兼容）
	out := []contractv1.MemoryItem{m.memories["mem-mock-1"], m.memories["mem-mock-2"]}
	m.mu.Unlock()
	return out, nil
}

// ensureMemoryStateLocked 在 m.memories 为空时初始化 2 个固定 mock memory；
// 必须由调用方持有 m.mu.Lock（写锁）。
func (m *MockAdapter) ensureMemoryStateLocked() {
	if len(m.memories) > 0 {
		return
	}
	mk := func(id string, hits int, pinned bool) contractv1.MemoryItem {
		return contractv1.MemoryItem{
			MemoryID:       id,
			AgentScope:     "agent-mock/global",
			ContentPreview: "remembered: prefer table-driven tests",
			SourceType:     "conversation",
			SourceRef:      "session-mock-1",
			CreatedAt:      mockTime,
			UpdatedAt:      mockTime,
			HitCount:       hits,
			Status:         "active",
			// ADR-022：is_pinned 真字段（取代旧 pinnedMemories 旁路 map）。mem-mock-1
			// 默认置顶，让默认 mock 模式下 Memory 列表/详情的 pin 排序 + icon + badge 可见
			//（否则 v0.10 视觉收口在不接真 daemon 时无法本地演示）。
			IsPinned:     pinned,
			Availability: complete("MemoryItem"),
		}
	}
	m.memories["mem-mock-1"] = mk("mem-mock-1", 5, true)
	m.memories["mem-mock-2"] = mk("mem-mock-2", 2, false)
}

func (m *MockAdapter) GetEvalRun(ctx context.Context, id string) (contractv1.EvalRun, error) {
	finished := mockTime.Add(5 * time.Minute)
	// task-6.1 v5 typed CaseResults — 3 case (2 passed / 1 failed) 演示 Comparison
	// regressions / fixes 用例；GetEvalRun 始终返同 mock 数据（不依赖 id），真实 Core
	// (task-7.1) 在 mock id 不存在时返 ErrNotFound — v1.0 mock 跳过 not-found 路径
	return contractv1.EvalRun{
		EvalRunID:      id,
		WorkspaceID:    "ws-mock-1",
		Status:         "succeeded",
		ConfigSnapshot: json.RawMessage(`{"suite":"smoke"}`),
		StartedAt:      mockTime,
		FinishedAt:     &finished,
		Metrics:        map[string]float64{"recall@10": 0.82, "mrr": 0.74, "precision": 0.88},
		CaseResults: []contractv1.CaseResult{
			{CaseID: "c1", Query: "query 1", ExpectedChunks: []string{"chunk-a"}, ActualChunks: []string{"chunk-a"}, Score: 0.95, Passed: true},
			{CaseID: "c2", Query: "query 2", ExpectedChunks: []string{"chunk-b"}, ActualChunks: []string{"chunk-b"}, Score: 0.78, Passed: true},
			{CaseID: "c3", Query: "query 3", ExpectedChunks: []string{"chunk-c"}, ActualChunks: []string{"chunk-x"}, Score: 0.21, Passed: false},
		},
		SchemaVersion: "v1",
		Availability:  complete("EvalRun"),
	}, nil
}

// TriggerEvalRun task-6.1 v5 prereq Mock 实现。
//   - 返新 EvalRun (Status="running"，metrics 空，case_results 空)
//   - eval_run_id 用 mock 内单调 atomic counter 保唯一（多次连发不撞）
//   - 真实 Core (task-7.1) 接受请求后立即返 → progress 经 GetEvalRun 轮询
func (m *MockAdapter) TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error) {
	cfg, _ := json.Marshal(req.ConfigSnapshot)
	seq := atomic.AddInt64(&m.evalRunSeq, 1)
	now := mockTime.Add(time.Duration(seq) * time.Second)
	return contractv1.EvalRun{
		EvalRunID:      fmt.Sprintf("eval-mock-%s-%d", req.WorkspaceID, seq),
		WorkspaceID:    req.WorkspaceID,
		Status:         "running",
		ConfigSnapshot: cfg,
		StartedAt:      now,
		FinishedAt:     nil,
		Metrics:        map[string]float64{},
		CaseResults:    []contractv1.CaseResult{},
		SchemaVersion:  "v1",
		Availability:   complete("EvalRun"),
	}, nil
}

func (m *MockAdapter) StreamObservability(ctx context.Context) (<-chan contractv1.ObservabilityEvent, error) {
	ch := make(chan contractv1.ObservabilityEvent, 2)
	ch <- contractv1.ObservabilityEvent{
		EventID:      "evt-mock-1",
		EventType:    "index.progress",
		Severity:     "info",
		Source:       "coreadapter.mock",
		Message:      "indexing 60/120",
		Timestamp:    mockTime,
		TraceID:      nil, // 未关联 trace：R7 显式 nil
		JobID:        strPtr("job-mock-1"),
		Availability: complete("ObservabilityEvent"),
	}
	ch <- contractv1.ObservabilityEvent{
		EventID:      "evt-mock-2",
		EventType:    "search.completed",
		Severity:     "info",
		Source:       "coreadapter.mock",
		Message:      "search done in 42ms",
		Timestamp:    mockTime.Add(time.Second),
		TraceID:      strPtr("trace-mock-1"),
		JobID:        nil,
		Availability: complete("ObservabilityEvent"),
	}
	close(ch)
	return ch, nil
}

// Phase 3 prereq v2 — 5 方法实现（GREEN commit）

func (m *MockAdapter) TriggerIndex(ctx context.Context, workspaceID string) (contractv1.IndexJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	jobID := fmt.Sprintf("job-mock-%d", m.nextID)
	started := mockTime
	job := contractv1.IndexJob{
		JobID:           jobID,
		WorkspaceID:     workspaceID,
		TriggerSource:   "console-ui",
		Status:          "queued",
		Stage:           "",
		ProcessedFiles:  0,
		TotalFiles:      0,
		FailedFiles:     0,
		SkippedFiles:    0,
		ErrorMessage:    nil,
		StartedAt:       &started,
		FinishedAt:      nil,
		LastHeartbeatAt: &started,
		Availability:    complete("IndexJob"),
	}
	m.jobs[jobID] = job

	// task-3.3 (issue #43)：注入了 publisher 则后台模拟 parse/chunk/embed/index 阶段进度。
	// 持锁捕获注入值传入 goroutine（race-clean）；goroutine 绑应用级 progressCtx（非入参 ctx）。
	if m.progressPub != nil {
		go m.simulateIndexProgress(m.progressCtx, m.progressPub, m.progressInterval, jobID)
	}
	return job, nil
}

func (m *MockAdapter) CancelIndex(ctx context.Context, jobID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[jobID]
	if !ok {
		return fmt.Errorf("job %s not found", jobID)
	}
	if job.Status == "cancelled" || job.Status == "succeeded" || job.Status == "failed" {
		return fmt.Errorf("job %s already in terminal state %s", jobID, job.Status)
	}
	finished := mockTime.Add(time.Minute)
	job.Status = "cancelled"
	job.FinishedAt = &finished
	m.jobs[jobID] = job
	return nil
}

func (m *MockAdapter) ListActiveIndexJobs(ctx context.Context) ([]contractv1.IndexJob, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	active := make([]contractv1.IndexJob, 0, len(m.jobs))
	for _, job := range m.jobs {
		if job.Status == "queued" || job.Status == "running" {
			active = append(active, job)
		}
	}
	return active, nil
}

func (m *MockAdapter) CreateWorkspace(ctx context.Context, req contractv1.WorkspaceCreate) (contractv1.Workspace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	wsID := fmt.Sprintf("ws-mock-%d", m.nextID)
	cfg, _ := json.Marshal(map[string]any{
		"allowlist": req.Allowlist,
		"denylist":  req.Denylist,
	})
	ws := contractv1.Workspace{
		WorkspaceID:    wsID,
		Name:           req.Name,
		RootPath:       req.RootPath,
		Status:         "ready",
		ConfigSnapshot: cfg,
		CreatedAt:      mockTime,
		UpdatedAt:      mockTime,
		Availability:   complete("Workspace"),
	}
	m.workspaces[wsID] = ws
	return ws, nil
}

func (m *MockAdapter) UpdateConfigWorkspace(ctx context.Context, id string, allowlist, denylist []string) (contractv1.Workspace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ws, ok := m.workspaces[id]
	if !ok {
		return contractv1.Workspace{}, fmt.Errorf("workspace %s not found", id)
	}
	cfg, _ := json.Marshal(map[string]any{
		"allowlist": allowlist,
		"denylist":  denylist,
	})
	ws.ConfigSnapshot = cfg
	ws.UpdatedAt = mockTime.Add(time.Minute)
	m.workspaces[id] = ws
	return ws, nil
}

func (m *MockAdapter) Health(ctx context.Context) (contractv1.CoreHealth, error) {
	return contractv1.CoreHealth{
		Status:                "healthy",
		ContractVersion:       contractv1.ContractVersion,
		LastConnectedAt:       timePtr(mockTime),
		ErrorReason:           nil, // 健康：R7 显式 nil
		MissingMustHaveFields: nil, // Mock 提供完整 must-have
	}, nil
}

// ────────── ContextForge v0.8 add-only mock impls ──────────

// GetChunkStats Mock 返确定性数据（Dashboard "已索引块" 演示）
func (m *MockAdapter) GetChunkStats(ctx context.Context, workspaceID string) (contractv1.ChunksStats, error) {
	return contractv1.ChunksStats{Total: 12345, TodayDelta: 234}, nil
}

// ListEvalRuns Mock 返单条已完成 eval（含 metrics 让 Dashboard 召回趋势可渲染）
func (m *MockAdapter) ListEvalRuns(ctx context.Context, filter contractv1.ListEvalRunsFilter) ([]contractv1.EvalRun, error) {
	finished := mockTime.Add(time.Hour)
	return []contractv1.EvalRun{
		{
			EvalRunID:      "eval-mock-1",
			WorkspaceID:    "ws-mock-1",
			Status:         "succeeded",
			StartedAt:      mockTime,
			FinishedAt:     &finished,
			Metrics:        map[string]float64{"recall@5": 0.78, "recall@10": 0.86, "precision@5": 0.71},
			CaseResults:    []contractv1.CaseResult{},
			SchemaVersion:  "v1",
			ConfigSnapshot: nil,
		},
	}, nil
}

// ListQueries Mock 返确定性几条最近查询
func (m *MockAdapter) ListQueries(ctx context.Context, limit int) ([]contractv1.QueryRecord, error) {
	return []contractv1.QueryRecord{
		{QueryID: "qry-mock-1", Query: "rerank scope 过滤", TsUnix: mockTime.Unix(), WorkspaceID: "ws-mock-1"},
		{QueryID: "qry-mock-2", Query: "memory deprecate API", TsUnix: mockTime.Unix() - 60, WorkspaceID: "ws-mock-1"},
	}, nil
}

// GetDetailedHealth Mock 返 healthy + 5 链路全 healthy
func (m *MockAdapter) GetDetailedHealth(ctx context.Context) (contractv1.CoreHealth, error) {
	h, _ := m.Health(ctx)
	latency := int64(42)
	mk := func(name string) contractv1.ComponentHealth {
		lat := int64(8)
		return contractv1.ComponentHealth{Name: name, Status: "healthy", LatencyMs: &lat}
	}
	h.Components = map[string]contractv1.ComponentHealth{
		"db":        mk("db"),
		"index":     mk("index"),
		"embed":     mk("embed"),
		"retriever": mk("retriever"),
		"eval":      mk("eval"),
	}
	h.TotalLatencyMs = &latency
	return h, nil
}

// Phase 5 prereq v3 — 4 memory 方法实现（GREEN commit）

func (m *MockAdapter) GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error) {
	m.mu.Lock()
	m.ensureMemoryStateLocked()
	mem, ok := m.memories[memoryID]
	m.mu.Unlock()
	if !ok {
		return contractv1.MemoryItem{}, fmt.Errorf("memory %s not found", memoryID)
	}
	return mem, nil
}

func (m *MockAdapter) PinMemory(ctx context.Context, memoryID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureMemoryStateLocked()
	mem, ok := m.memories[memoryID]
	if !ok {
		return fmt.Errorf("memory %s not found", memoryID)
	}
	// ADR-022：pin 落真字段 IsPinned=true（与 v0.10+ daemon 持久化语义一致）。
	// 仍非破坏性：不改 status / 不改 updated_at（与 deprecate / soft-delete 区分）。
	mem.IsPinned = true
	m.memories[memoryID] = mem
	return nil
}

func (m *MockAdapter) DeprecateMemory(ctx context.Context, memoryID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureMemoryStateLocked()
	mem, ok := m.memories[memoryID]
	if !ok {
		return fmt.Errorf("memory %s not found", memoryID)
	}
	if mem.Status == "deprecated" {
		return fmt.Errorf("memory %s already deprecated", memoryID)
	}
	mem.Status = "deprecated"
	mem.UpdatedAt = mockTime.Add(time.Minute)
	m.memories[memoryID] = mem
	return nil
}

func (m *MockAdapter) SoftDeleteMemory(ctx context.Context, memoryID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureMemoryStateLocked()
	mem, ok := m.memories[memoryID]
	if !ok {
		return fmt.Errorf("memory %s not found", memoryID)
	}
	if mem.Status == "soft_deleted" {
		return fmt.Errorf("memory %s already soft_deleted", memoryID)
	}
	mem.Status = "soft_deleted"
	mem.UpdatedAt = mockTime.Add(time.Minute)
	m.memories[memoryID] = mem
	// 不调 hard delete（spec §3 Out-of-Scope）— 记录仍存在
	return nil
}

// GetRetrievalTrace task-4.2 v4 prereq Mock 实现。v1.0 返确定性 trace 数据。
// 真实 HTTP/gRPC Adapter (task-7.1) 按 queryID 在 Core 侧查 + sentinel error
// mapping (ErrTraceNotFound)；Mock 不区分 queryID 始终成功。
func (m *MockAdapter) GetRetrievalTrace(ctx context.Context, queryID string) (contractv1.RetrievalTrace, error) {
	expanded := "mock query expanded"
	return contractv1.RetrievalTrace{
		TraceID:                  "trace-" + queryID,
		Query:                    "mock query for " + queryID,
		ExpandedQuery:            &expanded,
		CandidateGenerationSteps: []string{"lexical-bm25 top=50", "vector-ann top=30"},
		LexicalCandidatesCount:   50,
		VectorCandidatesCount:    30,
		RerankSteps:              []string{"cross-encoder-rerank topN=10"},
		ScopeFilterResult:        "scope=global kept 10/80",
		FinalContextCount:        10,
		Availability:             complete("RetrievalTrace"),
	}, nil
}
