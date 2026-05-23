// Package search_test 覆盖 task-4.1 §6 AC1-AC5。
//
// AC1 (TEST-4.1.1): query 提交触发 adapter.Search（D1 唯一边界）
// AC2 (TEST-4.1.2): 支持 vector / keyword / hybrid 三参数
// AC3 (TEST-4.1.3): 返 SearchResult 数组含 score/source/chunk_preview/citation must-have 字段
// AC4 (TEST-4.1.4): preview disabled 时 chunk_text_preview 被 MaybeRedactPreview 清空（D5 / R3）
// AC5 (TEST-4.1.5): 经 coreadapter Contract v1（adapter.Search 被调用计数 + 不绕过）
package search_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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

func init() { gin.SetMode(gin.TestMode) }

// callCounterAdapter 记录 adapter.Search 调用次数（AC5 / D1 边界证据）
type callCounterAdapter struct {
	*coreadapter.MockAdapter
	searchCalls int64
	lastReq     contractv1.SearchRequest
}

func (c *callCounterAdapter) Search(ctx context.Context, req contractv1.SearchRequest) (contractv1.SearchResult, contractv1.RetrievalTrace, error) {
	atomic.AddInt64(&c.searchCalls, 1)
	c.lastReq = req
	return c.MockAdapter.Search(ctx, req)
}

var _ coreadapter.CoreAdapter = (*callCounterAdapter)(nil)

// helper —— 起一个挂了 search.RegisterRoutes 的极薄 router（不挂 Auth/Readonly，
// 仅测 search handler 行为；中间件链已由 router_test.go 覆盖）
func newSearchRouter(adapter coreadapter.CoreAdapter, secCfg *security.Config, hub *observability.Hub) *gin.Engine {
	r := gin.New()
	api := r.Group("/api/v1")
	search.RegisterRoutes(api, adapter, secCfg, hub)
	return r
}

func postSearch(t *testing.T, r *gin.Engine, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	buf, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/search", bytes.NewReader(buf))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// SCEN-4.1.1 / AC1 / TEST-4.1.1: query 提交触发 adapter.Search 一次
func TestSearchHandlerTriggersAdapterSearch(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	hub := observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
	r := newSearchRouter(adapter, secCfg, hub)

	rec := postSearch(t, r, map[string]any{
		"query":            "为什么 XXX 搜不到",
		"workspace_id":     "ws-mock-1",
		"retrieval_method": "hybrid",
		"top_k":            10,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d, body=%s", rec.Code, rec.Body.String())
	}
	if got := atomic.LoadInt64(&adapter.searchCalls); got != 1 {
		t.Fatalf("期望 adapter.Search 调用 1 次，实际 %d", got)
	}
	if adapter.lastReq.Query != "为什么 XXX 搜不到" {
		t.Fatalf("adapter 收到的 query 不对：%q", adapter.lastReq.Query)
	}
}

// SCEN-4.1.2 / AC2 / TEST-4.1.2: 支持 vector / keyword / hybrid 三参数
func TestSearchHandlerSupportsThreeRetrievalMethods(t *testing.T) {
	for _, method := range []string{"vector", "keyword", "hybrid"} {
		t.Run("TEST-4.1.2: method="+method, func(t *testing.T) {
			adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
			secCfg := &security.Config{PreviewEnabled: true}
			hub := observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
			r := newSearchRouter(adapter, secCfg, hub)

			rec := postSearch(t, r, map[string]any{
				"query":            "hello",
				"workspace_id":     "ws-mock-1",
				"retrieval_method": method,
				"top_k":            5,
			})
			if rec.Code != http.StatusOK {
				t.Fatalf("method=%s 期望 200，实际 %d body=%s", method, rec.Code, rec.Body.String())
			}
			if adapter.lastReq.RetrievalMethod != method {
				t.Fatalf("adapter 收到的 retrieval_method 不对：%q != %q", adapter.lastReq.RetrievalMethod, method)
			}
		})
	}
}

// SCEN-4.1.3 / AC3 / TEST-4.1.3: 返 SearchResult 数组含 score/source/chunk_preview/citation
func TestSearchHandlerReturnsTopKWithMustHaveFields(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	hub := observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
	r := newSearchRouter(adapter, secCfg, hub)

	rec := postSearch(t, r, map[string]any{
		"query":            "hello",
		"workspace_id":     "ws-mock-1",
		"retrieval_method": "hybrid",
		"top_k":            3,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	var got []contractv1.SearchResult
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response 非 SearchResult 数组：%v body=%s", err, rec.Body.String())
	}
	if len(got) == 0 {
		t.Fatalf("期望返 ≥1 条 SearchResult，实际 0；top_k=3 应被 mock 视作 3")
	}
	if len(got) != 3 {
		t.Fatalf("期望 top_k=3 返 3 条结果，实际 %d", len(got))
	}
	// 每条必带 must-have 字段
	for i, r := range got {
		if r.ResultID == "" {
			t.Fatalf("第 %d 条 ResultID 空", i)
		}
		if r.SourceFilePath == "" {
			t.Fatalf("第 %d 条 SourceFilePath 空", i)
		}
		if r.ChunkTextPreview == "" {
			t.Fatalf("第 %d 条 ChunkTextPreview 空（PreviewEnabled=true 应保留）", i)
		}
		if r.Citation.CitationID == "" {
			t.Fatalf("第 %d 条 Citation.CitationID 空", i)
		}
	}
	// 按 score 降序（AC3 要求 mock 返回多条不同 score，BFF 同序返还前端排序）
	for i := 1; i < len(got); i++ {
		if got[i-1].Score < got[i].Score {
			t.Fatalf("结果未按 score 降序：第 %d 条 score=%v < 第 %d 条 score=%v",
				i-1, got[i-1].Score, i, got[i].Score)
		}
	}
}

// SCEN-4.1.4 / AC4 / TEST-4.1.4: preview disabled 时 ChunkTextPreview 被清空（D5 / R3）
func TestSearchHandlerRedactsPreviewWhenDisabled(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	// PreviewEnabled=false（默认 secure-by-default）— MaybeRedactPreview 清字段
	secCfg := &security.Config{PreviewEnabled: false}
	hub := observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
	r := newSearchRouter(adapter, secCfg, hub)

	rec := postSearch(t, r, map[string]any{
		"query":            "secret",
		"workspace_id":     "ws-mock-1",
		"retrieval_method": "hybrid",
		"top_k":            2,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	var got []contractv1.SearchResult
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	for i, r := range got {
		if r.ChunkTextPreview != "" {
			t.Fatalf("PreviewEnabled=false 时第 %d 条 ChunkTextPreview 应为空，实际 %q", i, r.ChunkTextPreview)
		}
	}
}

// SCEN-4.1.5 / AC5 / TEST-4.1.5: 经 coreadapter Contract v1（D1 唯一边界 — handler
// 不绕过 adapter；adapter.Search 被调用次数 = 客户端请求数）
func TestSearchHandlerOnlyViaCoreAdapter(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	hub := observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
	r := newSearchRouter(adapter, secCfg, hub)

	// 连发 5 次 → 应 5 次都经 adapter.Search
	for i := 0; i < 5; i++ {
		_ = postSearch(t, r, map[string]any{
			"query":            "h",
			"workspace_id":     "ws-mock-1",
			"retrieval_method": "vector",
			"top_k":            1,
		})
	}
	if got := atomic.LoadInt64(&adapter.searchCalls); got != 5 {
		t.Fatalf("期望 adapter.Search 调用 5 次，实际 %d（handler 可能绕过 adapter 直连 Core）", got)
	}
}

// TEST-4.1.6 边界：top_k 0/超量请求 — handler 应 400 拒绝（防 mock 死循环 + Core 浪费）
func TestSearchHandlerRejectsInvalidTopK(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	hub := observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
	r := newSearchRouter(adapter, secCfg, hub)

	// phase-4-done chore: 上限从 50 → 2000（对齐 task-4.2 VirtualResultList 演示需求）
	for _, k := range []int{0, -1, 2001, 10000} {
		t.Run("top_k="+strconv.Itoa(k), func(t *testing.T) {
			rec := postSearch(t, r, map[string]any{
				"query":            "h",
				"workspace_id":     "ws-mock-1",
				"retrieval_method": "hybrid",
				"top_k":            k,
			})
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("top_k=%d 期望 400，实际 %d body=%s", k, rec.Code, rec.Body.String())
			}
		})
	}
}

// TEST-4.1.4c (reviewer PR #52 Major fix): Preview=false 时 hub.Publish message
// 字段不应含 query 原文（D5 / R3 防 audit log / SSE 订阅端泄露敏感 query）。
func TestSearchHandlerPublishHidesQueryWhenPreviewDisabled(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: false}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
	// 订阅 hub 拿 publish 事件
	client := hub.Subscribe()
	defer hub.Unsubscribe(client)

	r := newSearchRouter(adapter, secCfg, hub)
	const sensitive = "我的银行密码是 hunter2"
	rec := postSearch(t, r, map[string]any{
		"query":            sensitive,
		"workspace_id":     "ws-mock-1",
		"retrieval_method": "hybrid",
		"top_k":            2,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}

	// 拿最新 search_completed event（短超时避 flaky）
	deadline := time.After(500 * time.Millisecond)
	var got contractv1.ObservabilityEvent
	for {
		select {
		case <-deadline:
			t.Fatalf("未收到 search_completed 事件")
		case ev, ok := <-client.Send:
			if !ok {
				t.Fatalf("hub client closed prematurely")
			}
			if ev.EventType != "search_completed" {
				continue
			}
			got = ev
			if strings.Contains(got.Message, sensitive) {
				t.Fatalf("D5 违反：Preview=false 时 hub message 含 query 原文：%q", got.Message)
			}
			// 必须含 query_len 元数据（不带原文也要可追溯）
			if !strings.Contains(got.Message, "query_len=") {
				t.Fatalf("期望 message 含 query_len=N 元数据，实际 %q", got.Message)
			}
			return
		}
	}
}

// TEST-4.1.4d: Preview=true 时 hub.Publish message 含 query 原文（preview 开关已显式开启）
func TestSearchHandlerPublishIncludesQueryWhenPreviewEnabled(t *testing.T) {
	adapter := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
	secCfg := &security.Config{PreviewEnabled: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
	client := hub.Subscribe()
	defer hub.Unsubscribe(client)

	r := newSearchRouter(adapter, secCfg, hub)
	const q = "hello world"
	_ = postSearch(t, r, map[string]any{
		"query":            q,
		"workspace_id":     "ws-mock-1",
		"retrieval_method": "hybrid",
		"top_k":            2,
	})
	deadline := time.After(500 * time.Millisecond)
	for {
		select {
		case <-deadline:
			t.Fatalf("未收到 search_completed 事件")
		case ev, ok := <-client.Send:
			if !ok {
				t.Fatalf("hub client closed prematurely")
			}
			if ev.EventType != "search_completed" {
				continue
			}
			if !strings.Contains(ev.Message, q) {
				t.Fatalf("PreviewEnabled=true 时 message 应含 query 原文，实际 %q", ev.Message)
			}
			return
		}
	}
}
