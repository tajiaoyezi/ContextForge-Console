// Package coreadapter task-7.1 §5.3 GRPCAdapter — v1.0 SPEC-DRIFT 自决变通 B
// scaffold-only：struct + CoreAdapter interface 全实现（全部返 ErrNotImplemented）。
//
// 完整 gRPC 实施（含 google.golang.org/grpc 依赖、protobuf 定义、client 调用）
// 留 v1.x；详 SPEC-DRIFT-task-7.1.md 自决变通 B 决策。
//
// 当前 scaffold 兑现：
//   1. CoreAdapter interface 编译期满足（Go type check 守门）
//   2. factory.go ModeGRPC 路径可走（返 GRPCAdapter 实例而非 nil）
//   3. 调用任一方法都明确返 ErrNotImplemented（vs 静默零值 panic 危险）
//
// 切真 gRPC 时：仅本文件改 + go.mod 加 grpc/protobuf 依赖；调用方零改动（factory
// 接口稳定）。
package coreadapter

import (
	"context"
	"errors"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// GRPCAdapter task-7.1 v1.0 scaffold（spec §3 AC1 "实现 gRPC Adapter" → 编译期
// 满足 + SPEC-DRIFT B 文档留痕；实运行时 v1.x 落地）。
type GRPCAdapter struct {
	addr string
	auth authInjector
}

// NewGRPCAdapter 建 scaffold。v1.0：cfg.GRPCAddr 必填校验保留，正确返实例。
func NewGRPCAdapter(cfg *Config) (*GRPCAdapter, error) {
	if cfg == nil {
		return nil, errors.New("GRPCAdapter: nil config")
	}
	if cfg.GRPCAddr == "" {
		return nil, errors.New("GRPCAdapter: GRPCAddr 必填 (env CONSOLE_API_CORE_GRPC_ADDR)")
	}
	return &GRPCAdapter{addr: cfg.GRPCAddr, auth: newAuthInjector(cfg)}, nil
}

// 编译期断言：GRPCAdapter 必须满足 CoreAdapter interface。
var _ CoreAdapter = (*GRPCAdapter)(nil)

// notImplemented v1.0 scaffold 所有方法的统一错误返回。
func notImplemented(method string) error {
	return errors.New("GRPCAdapter." + method + ": " + ErrNotImplemented.Error() + " (v1.0 scaffold-only; 完整 gRPC 实施留 v1.x，详 SPEC-DRIFT-task-7.1 自决变通 B)")
}

func (a *GRPCAdapter) ContractVersion() string { return contractv1.ContractVersion }

func (a *GRPCAdapter) GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error) {
	return contractv1.Workspace{}, notImplemented("GetWorkspace")
}
func (a *GRPCAdapter) ListWorkspaces(ctx context.Context) ([]contractv1.Workspace, error) {
	return nil, notImplemented("ListWorkspaces")
}
func (a *GRPCAdapter) CreateWorkspace(ctx context.Context, req contractv1.WorkspaceCreate) (contractv1.Workspace, error) {
	return contractv1.Workspace{}, notImplemented("CreateWorkspace")
}
func (a *GRPCAdapter) UpdateConfigWorkspace(ctx context.Context, id string, allowlist, denylist []string) (contractv1.Workspace, error) {
	return contractv1.Workspace{}, notImplemented("UpdateConfigWorkspace")
}

func (a *GRPCAdapter) GetIndexJob(ctx context.Context, id string) (contractv1.IndexJob, error) {
	return contractv1.IndexJob{}, notImplemented("GetIndexJob")
}
func (a *GRPCAdapter) TriggerIndex(ctx context.Context, workspaceID string) (contractv1.IndexJob, error) {
	return contractv1.IndexJob{}, notImplemented("TriggerIndex")
}
func (a *GRPCAdapter) CancelIndex(ctx context.Context, jobID string) error {
	return notImplemented("CancelIndex")
}
func (a *GRPCAdapter) ListActiveIndexJobs(ctx context.Context) ([]contractv1.IndexJob, error) {
	return nil, notImplemented("ListActiveIndexJobs")
}

func (a *GRPCAdapter) Search(ctx context.Context, req contractv1.SearchRequest) (contractv1.SearchResult, contractv1.RetrievalTrace, error) {
	return contractv1.SearchResult{}, contractv1.RetrievalTrace{}, notImplemented("Search")
}
func (a *GRPCAdapter) GetRetrievalTrace(ctx context.Context, queryID string) (contractv1.RetrievalTrace, error) {
	return contractv1.RetrievalTrace{}, notImplemented("GetRetrievalTrace")
}
func (a *GRPCAdapter) GetSourceChunk(ctx context.Context, id string) (contractv1.SourceChunk, error) {
	return contractv1.SourceChunk{}, notImplemented("GetSourceChunk")
}

func (a *GRPCAdapter) ListMemory(ctx context.Context, scope contractv1.AgentScope) ([]contractv1.MemoryItem, error) {
	return nil, notImplemented("ListMemory")
}
func (a *GRPCAdapter) GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error) {
	return contractv1.MemoryItem{}, notImplemented("GetMemory")
}
func (a *GRPCAdapter) PinMemory(ctx context.Context, memoryID string) error {
	return notImplemented("PinMemory")
}
func (a *GRPCAdapter) DeprecateMemory(ctx context.Context, memoryID string) error {
	return notImplemented("DeprecateMemory")
}
func (a *GRPCAdapter) SoftDeleteMemory(ctx context.Context, memoryID string) error {
	return notImplemented("SoftDeleteMemory")
}

func (a *GRPCAdapter) GetEvalRun(ctx context.Context, id string) (contractv1.EvalRun, error) {
	return contractv1.EvalRun{}, notImplemented("GetEvalRun")
}
func (a *GRPCAdapter) TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error) {
	return contractv1.EvalRun{}, notImplemented("TriggerEvalRun")
}

func (a *GRPCAdapter) StreamObservability(ctx context.Context) (<-chan contractv1.ObservabilityEvent, error) {
	return nil, notImplemented("StreamObservability")
}
func (a *GRPCAdapter) Health(ctx context.Context) (contractv1.CoreHealth, error) {
	return contractv1.CoreHealth{}, notImplemented("Health")
}

// v0.8 add-only endpoints — scaffold (待 gRPC 完整实施 v1.x 时落地)
func (a *GRPCAdapter) GetChunkStats(ctx context.Context, workspaceID string) (contractv1.ChunksStats, error) {
	return contractv1.ChunksStats{}, notImplemented("GetChunkStats")
}
func (a *GRPCAdapter) ListEvalRuns(ctx context.Context, filter contractv1.ListEvalRunsFilter) ([]contractv1.EvalRun, error) {
	return nil, notImplemented("ListEvalRuns")
}
func (a *GRPCAdapter) ListQueries(ctx context.Context, limit int) ([]contractv1.QueryRecord, error) {
	return nil, notImplemented("ListQueries")
}
func (a *GRPCAdapter) GetDetailedHealth(ctx context.Context) (contractv1.CoreHealth, error) {
	return contractv1.CoreHealth{}, notImplemented("GetDetailedHealth")
}
