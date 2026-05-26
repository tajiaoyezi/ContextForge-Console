// Package coreadapter task-7.1 §5.3 HTTPAdapter — 经 REST 调真实 Core HTTP Server。
//
// D1：实现 CoreAdapter interface 全部方法；feature 模块经 NewCoreAdapter(cfg) 切换
//     adapter 形态，HTTPAdapter / MockAdapter 行为契约一致（conformance suite 守门）。
// D5：v1.0 默认 trusted-network 认证（PRD §Open Questions 收口）— 经
//     authInjector 接口注入 Authorization header / mTLS / no-auth；config.AuthMode
//     选实现。
// D8：错误码经 sentinel errors (ErrNotFound / ErrConflict / ErrCoreUnavailable) 跨
//     wire transport 一致；HTTP status code → sentinel mapping 在 mapError() 收敛。
//
// 注：本 adapter 在 v1.0 task-7.1 主要面向 fake httptest server (conformance suite)；
// 真实 Core 接入由 task-7.3 docker compose 起 + env CONSOLE_API_CORE_MODE=http 启用。
package coreadapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// HTTPAdapter 经 REST 调真实 Core HTTP Server（D8 四 adapter 形态之一）。
type HTTPAdapter struct {
	client  *http.Client
	baseURL string
	auth    authInjector
}

// NewHTTPAdapter 建 HTTP Adapter（D5 secure-by-default：BaseURL 必填，缺则报错）。
//   - reviewer PR #57 FIX-4：AuthMode=mtls 在本 task v1.0 未实现 → fail-loud 拒绝
//     启动（不静默 fallback 到 noop；mTLS 实施留 v1.x）
func NewHTTPAdapter(cfg *Config) (*HTTPAdapter, error) {
	if cfg == nil {
		return nil, errors.New("HTTPAdapter: nil config")
	}
	if strings.TrimSpace(cfg.HTTPBaseURL) == "" {
		return nil, errors.New("HTTPAdapter: HTTPBaseURL 必填 (env CONSOLE_API_CORE_HTTP_BASE_URL)")
	}
	if cfg.AuthMode == "mtls" {
		return nil, errors.New("HTTPAdapter: AuthMode=mtls 留 v1.x 未实现 — 请用 'trusted-network' (默认) 或 'token' (env CONSOLE_API_CORE_AUTH_MODE=token + CONSOLE_API_CORE_AUTH_TOKEN)")
	}
	timeout := cfg.HTTPTimeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &HTTPAdapter{
		client:  &http.Client{Timeout: timeout},
		baseURL: strings.TrimRight(cfg.HTTPBaseURL, "/"),
		auth:    newAuthInjector(cfg),
	}, nil
}

// 编译期断言：HTTPAdapter 必须满足 CoreAdapter interface。
var _ CoreAdapter = (*HTTPAdapter)(nil)

// ContractVersion 返 contractv1（与 Mock 同）。
func (a *HTTPAdapter) ContractVersion() string {
	return contractv1.ContractVersion
}

// ────────── helpers ──────────

// reqOption 在 http.Request build + auth.inject 之后应用的 mutator
// （ContextForge v0.7 起：X-Confirm: yes 必须注入 W4 / M4 / M5 三 destructive endpoint，
//  不带返 412 PRECONDITION_FAILED — 详见 docs/integration/contextforge-http-checklist.md §1.8）
type reqOption func(*http.Request)

// withConfirm 注入 X-Confirm: yes (ContextForge ADR-017 D2 destructive op gating)
func withConfirm() reqOption {
	return func(r *http.Request) {
		r.Header.Set("X-Confirm", "yes")
	}
}

// callJSON 通用 HTTP JSON 调用：method/path/body/respOut → 返 error（含 sentinel mapping）。
// respOut == nil 时不解 body（仅校验 status）。
// 可变 opts 在 auth.inject 后应用（如 withConfirm() 注入 X-Confirm header）。
func (a *HTTPAdapter) callJSON(ctx context.Context, method, path string, body any, respOut any, opts ...reqOption) error {
	var reqBody io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal body: %w", err)
		}
		reqBody = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if a.auth != nil {
		a.auth.inject(req)
	}
	for _, opt := range opts {
		opt(req)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		// ctx Canceled / DeadlineExceeded 透传给 caller
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("%w: %s", ErrCoreUnavailable, err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode == http.StatusConflict || resp.StatusCode == http.StatusPreconditionFailed {
		return ErrConflict
	}
	if resp.StatusCode >= 500 {
		return fmt.Errorf("%w: HTTP %d", ErrCoreUnavailable, resp.StatusCode)
	}
	if resp.StatusCode >= 400 {
		buf, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(buf))
	}
	if respOut == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(respOut); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

// ────────── Workspace ──────────

func (a *HTTPAdapter) GetWorkspace(ctx context.Context, id string) (contractv1.Workspace, error) {
	var w contractv1.Workspace
	err := a.callJSON(ctx, http.MethodGet, "/v1/workspaces/"+url.PathEscape(id), nil, &w)
	return w, err
}

func (a *HTTPAdapter) ListWorkspaces(ctx context.Context) ([]contractv1.Workspace, error) {
	var ws []contractv1.Workspace
	err := a.callJSON(ctx, http.MethodGet, "/v1/workspaces", nil, &ws)
	return ws, err
}

func (a *HTTPAdapter) CreateWorkspace(ctx context.Context, req contractv1.WorkspaceCreate) (contractv1.Workspace, error) {
	var w contractv1.Workspace
	err := a.callJSON(ctx, http.MethodPost, "/v1/workspaces", req, &w)
	return w, err
}

func (a *HTTPAdapter) UpdateConfigWorkspace(ctx context.Context, id string, allowlist, denylist []string) (contractv1.Workspace, error) {
	var w contractv1.Workspace
	body := map[string]any{"allowlist": allowlist, "denylist": denylist}
	err := a.callJSON(ctx, http.MethodPatch, "/v1/workspaces/"+url.PathEscape(id)+"/config", body, &w, withConfirm())
	return w, err
}

// ────────── IndexJob ──────────

func (a *HTTPAdapter) GetIndexJob(ctx context.Context, id string) (contractv1.IndexJob, error) {
	var j contractv1.IndexJob
	err := a.callJSON(ctx, http.MethodGet, "/v1/index-jobs/"+url.PathEscape(id), nil, &j)
	return j, err
}

func (a *HTTPAdapter) TriggerIndex(ctx context.Context, workspaceID string) (contractv1.IndexJob, error) {
	var j contractv1.IndexJob
	body := map[string]any{"workspace_id": workspaceID}
	err := a.callJSON(ctx, http.MethodPost, "/v1/index-jobs", body, &j)
	return j, err
}

func (a *HTTPAdapter) CancelIndex(ctx context.Context, jobID string) error {
	return a.callJSON(ctx, http.MethodPost, "/v1/index-jobs/"+url.PathEscape(jobID)+"/cancel", nil, nil)
}

func (a *HTTPAdapter) ListActiveIndexJobs(ctx context.Context) ([]contractv1.IndexJob, error) {
	var jobs []contractv1.IndexJob
	err := a.callJSON(ctx, http.MethodGet, "/v1/index-jobs?status=active", nil, &jobs)
	return jobs, err
}

// ────────── Search ──────────

func (a *HTTPAdapter) Search(ctx context.Context, req contractv1.SearchRequest) (contractv1.SearchResult, contractv1.RetrievalTrace, error) {
	// REST contract：POST /v1/search 返 { result, trace } 复合对象
	var wrap struct {
		Result contractv1.SearchResult   `json:"result"`
		Trace  contractv1.RetrievalTrace `json:"trace"`
	}
	err := a.callJSON(ctx, http.MethodPost, "/v1/search", req, &wrap)
	return wrap.Result, wrap.Trace, err
}

func (a *HTTPAdapter) GetRetrievalTrace(ctx context.Context, queryID string) (contractv1.RetrievalTrace, error) {
	var t contractv1.RetrievalTrace
	err := a.callJSON(ctx, http.MethodGet, "/v1/search/"+url.PathEscape(queryID)+"/trace", nil, &t)
	if errors.Is(err, ErrNotFound) {
		return t, ErrTraceNotFound
	}
	return t, err
}

func (a *HTTPAdapter) GetSourceChunk(ctx context.Context, id string) (contractv1.SourceChunk, error) {
	var c contractv1.SourceChunk
	err := a.callJSON(ctx, http.MethodGet, "/v1/source-chunks/"+url.PathEscape(id), nil, &c)
	return c, err
}

// ────────── Memory ──────────

func (a *HTTPAdapter) ListMemory(ctx context.Context, scope contractv1.AgentScope) ([]contractv1.MemoryItem, error) {
	var items []contractv1.MemoryItem
	q := url.Values{}
	if scope.AgentID != "" {
		q.Set("agent_id", scope.AgentID)
	}
	if scope.Scope != "" {
		q.Set("scope", scope.Scope)
	}
	if scope.Namespace != "" {
		q.Set("namespace", scope.Namespace)
	}
	path := "/v1/memory"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	err := a.callJSON(ctx, http.MethodGet, path, nil, &items)
	return items, err
}

func (a *HTTPAdapter) GetMemory(ctx context.Context, memoryID string) (contractv1.MemoryItem, error) {
	var m contractv1.MemoryItem
	err := a.callJSON(ctx, http.MethodGet, "/v1/memory/"+url.PathEscape(memoryID), nil, &m)
	return m, err
}

func (a *HTTPAdapter) PinMemory(ctx context.Context, memoryID string) error {
	return a.callJSON(ctx, http.MethodPost, "/v1/memory/"+url.PathEscape(memoryID)+"/pin", nil, nil)
}

func (a *HTTPAdapter) DeprecateMemory(ctx context.Context, memoryID string) error {
	return a.callJSON(ctx, http.MethodPost, "/v1/memory/"+url.PathEscape(memoryID)+"/deprecate", nil, nil, withConfirm())
}

func (a *HTTPAdapter) SoftDeleteMemory(ctx context.Context, memoryID string) error {
	return a.callJSON(ctx, http.MethodPost, "/v1/memory/"+url.PathEscape(memoryID)+"/soft-delete", nil, nil, withConfirm())
}

// ────────── Eval ──────────

func (a *HTTPAdapter) GetEvalRun(ctx context.Context, id string) (contractv1.EvalRun, error) {
	var r contractv1.EvalRun
	err := a.callJSON(ctx, http.MethodGet, "/v1/eval-runs/"+url.PathEscape(id), nil, &r)
	return r, err
}

func (a *HTTPAdapter) TriggerEvalRun(ctx context.Context, req contractv1.EvalRunCreate) (contractv1.EvalRun, error) {
	var r contractv1.EvalRun
	err := a.callJSON(ctx, http.MethodPost, "/v1/eval-runs", req, &r)
	return r, err
}

// ────────── Observability + Health ──────────

// StreamObservability v1.0 HTTPAdapter 用 long-poll 桥接 SSE — 简化实现：单次拉
// 最近 events 集合，返 chan close 后 caller 再 call。完整 SSE long-poll loop 留
// task-7.2 跨链路聚合接入时按需扩。
func (a *HTTPAdapter) StreamObservability(ctx context.Context) (<-chan contractv1.ObservabilityEvent, error) {
	ch := make(chan contractv1.ObservabilityEvent, 16)
	var events []contractv1.ObservabilityEvent
	if err := a.callJSON(ctx, http.MethodGet, "/v1/observability/events", nil, &events); err != nil {
		close(ch)
		return ch, err
	}
	go func() {
		defer close(ch)
		for _, ev := range events {
			select {
			case <-ctx.Done():
				return
			case ch <- ev:
			}
		}
	}()
	return ch, nil
}

func (a *HTTPAdapter) Health(ctx context.Context) (contractv1.CoreHealth, error) {
	var h contractv1.CoreHealth
	err := a.callJSON(ctx, http.MethodGet, "/v1/health", nil, &h)
	return h, err
}

// ────────── ContextForge v0.8 add-only endpoints ──────────

// GetChunkStats —— v0.8 P1 #3 GET /v1/stats/chunks
func (a *HTTPAdapter) GetChunkStats(ctx context.Context, workspaceID string) (contractv1.ChunksStats, error) {
	var s contractv1.ChunksStats
	path := "/v1/stats/chunks"
	if workspaceID != "" {
		q := url.Values{}
		q.Set("workspace_id", workspaceID)
		path += "?" + q.Encode()
	}
	err := a.callJSON(ctx, http.MethodGet, path, nil, &s)
	return s, err
}

// ListEvalRuns —— v0.8 P1 #4 GET /v1/eval-runs (list with filter)
func (a *HTTPAdapter) ListEvalRuns(ctx context.Context, filter contractv1.ListEvalRunsFilter) ([]contractv1.EvalRun, error) {
	var runs []contractv1.EvalRun
	q := url.Values{}
	if filter.WorkspaceID != "" {
		q.Set("workspace_id", filter.WorkspaceID)
	}
	if filter.Status != "" {
		q.Set("status", filter.Status)
	}
	if filter.Limit > 0 {
		q.Set("limit", strconv.Itoa(filter.Limit))
	}
	path := "/v1/eval-runs"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	err := a.callJSON(ctx, http.MethodGet, path, nil, &runs)
	return runs, err
}

// ListQueries —— v0.8 P1 #5 GET /v1/queries (recent search queries)
func (a *HTTPAdapter) ListQueries(ctx context.Context, limit int) ([]contractv1.QueryRecord, error) {
	var rows []contractv1.QueryRecord
	path := "/v1/queries"
	if limit > 0 {
		path += "?limit=" + strconv.Itoa(limit)
	}
	err := a.callJSON(ctx, http.MethodGet, path, nil, &rows)
	return rows, err
}

// GetDetailedHealth —— v0.8 P2 #7 GET /v1/health?detailed=true (ADR-020 5 链路细分)
func (a *HTTPAdapter) GetDetailedHealth(ctx context.Context) (contractv1.CoreHealth, error) {
	var h contractv1.CoreHealth
	err := a.callJSON(ctx, http.MethodGet, "/v1/health?detailed=true", nil, &h)
	return h, err
}
