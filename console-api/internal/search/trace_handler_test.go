// Package search task-4.2 §6 AC1-AC5 trace handler 测试 (extends handler_test.go)。
//
// AC1 (TEST-4.2.1): GET /search/:query_id/trace 返 RetrievalTrace 含
//   candidate_generation_steps / rerank_steps / scope_filter_result / final_context_count
// AC5 (TEST-4.2.5): trace 经 coreadapter Contract v1（adapter.GetRetrievalTrace
//   被调用计数 + 不绕过）
package search_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/search"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// callCounterTraceAdapter 记录 adapter.GetRetrievalTrace 调用计数（AC5 D1 证据）
type callCounterTraceAdapter struct {
	*coreadapter.MockAdapter
	traceCalls int64
	lastID     string
}

func (c *callCounterTraceAdapter) GetRetrievalTrace(ctx context.Context, id string) (contractv1.RetrievalTrace, error) {
	atomic.AddInt64(&c.traceCalls, 1)
	c.lastID = id
	return c.MockAdapter.GetRetrievalTrace(ctx, id)
}

var _ coreadapter.CoreAdapter = (*callCounterTraceAdapter)(nil)

func newTraceRouter(adapter coreadapter.CoreAdapter, secCfg *security.Config, hub *observability.Hub) *gin.Engine {
	r := gin.New()
	api := r.Group("/api/v1")
	search.RegisterRoutes(api, adapter, secCfg, hub)
	return r
}

func getTrace(t *testing.T, r *gin.Engine, queryID string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/search/"+queryID+"/trace", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// SCEN-4.2.1 / AC1 / TEST-4.2.1: 返 RetrievalTrace 含 must-have 字段
func TestRetrievalTraceHandlerReturnsMustHaveFields(t *testing.T) {
	adapter := &callCounterTraceAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
	r := newTraceRouter(adapter, secCfg, hub)

	rec := getTrace(t, r, "q-mock-1")
	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	var got contractv1.RetrievalTrace
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body 非 RetrievalTrace：%v", err)
	}
	if got.TraceID == "" {
		t.Fatalf("TraceID 空")
	}
	if len(got.CandidateGenerationSteps) == 0 {
		t.Fatalf("CandidateGenerationSteps 空 — AC1 must-have 字段缺")
	}
	if len(got.RerankSteps) == 0 {
		t.Fatalf("RerankSteps 空 — AC1 must-have 字段缺")
	}
	if got.ScopeFilterResult == "" {
		t.Fatalf("ScopeFilterResult 空 — AC1 must-have 字段缺")
	}
}

// SCEN-4.2.5 / AC5 / TEST-4.2.5: 经 coreadapter Contract v1（D1 唯一边界）
func TestRetrievalTraceHandlerOnlyViaCoreAdapter(t *testing.T) {
	adapter := &callCounterTraceAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
	r := newTraceRouter(adapter, secCfg, hub)

	for i := 0; i < 3; i++ {
		rec := getTrace(t, r, "q-mock-x")
		if rec.Code != http.StatusOK {
			t.Fatalf("第 %d 调期望 200，实际 %d", i, rec.Code)
		}
	}
	if got := atomic.LoadInt64(&adapter.traceCalls); got != 3 {
		t.Fatalf("期望 adapter.GetRetrievalTrace 调用 3 次，实际 %d", got)
	}
	if adapter.lastID != "q-mock-x" {
		t.Fatalf("adapter 收到 queryID 不对：%q", adapter.lastID)
	}
}

// notFoundTraceAdapter 覆写 GetRetrievalTrace 返 ErrTraceNotFound（mock 总成功，
// 无法注入 sentinel error，故手写 stub 触发 handler 的 404 映射分支）。
type notFoundTraceAdapter struct {
	*coreadapter.MockAdapter
}

func (a *notFoundTraceAdapter) GetRetrievalTrace(ctx context.Context, id string) (contractv1.RetrievalTrace, error) {
	return contractv1.RetrievalTrace{}, coreadapter.ErrTraceNotFound
}

var _ coreadapter.CoreAdapter = (*notFoundTraceAdapter)(nil)

// AC1 边界：query_id 不存在 → adapter 返 ErrTraceNotFound → handler 应映射 404
// （task-7.1 sentinel errors 已落地；reviewer PR #53 FIX-4 deferred 项回填为强校验）。
func TestRetrievalTraceHandlerNotFound(t *testing.T) {
	adapter := &notFoundTraceAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
	r := newTraceRouter(adapter, secCfg, hub)

	rec := getTrace(t, r, "nonexistent-id")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("adapter 返 ErrTraceNotFound 期望 404，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	// body 断言锁紧契约：防未来误把 404 改成不同 message 的回归
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("404 body 非 JSON 对象：%v body=%s", err, rec.Body.String())
	}
	if body["error"] != "trace not found" {
		t.Fatalf("404 body error 字段期望 \"trace not found\"，实际 %q", body["error"])
	}
}
