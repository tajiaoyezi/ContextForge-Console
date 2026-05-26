// Package testhelper task-7.1 §3 In Scope — 起 httptest fake HTTP server，
// REST endpoint 路由按 HTTPAdapter 约定，handler 返 MockAdapter 同款数据，供
// conformance suite 验证 HTTP Adapter 与 Mock 行为契约一致。
//
// 仅供测试使用：本包导入 `net/http/httptest`（不进 prod binary）；testing.T
// 参数确保只能在 _test.go 上下文调用 — testhelper.NewFakeHTTPServer(t *testing.T)
// 签名机械守门 prod 代码无法误引（testing 包仅 _test.go 可 import）。
// reviewer PR #57 FIX-6 backlog：本注释 + testing.T 参数双重隔离。
package testhelper

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// NewFakeHTTPServer 起 httptest server，REST handler 直接代理一个 MockAdapter 实例
// （fake-as-real：让 HTTPAdapter 跑同 conformance 用例 + 拿同款 mock 数据）。
//
// caller 用 srv.URL 作 HTTPAdapter 的 BaseURL。defer srv.Close()。
func NewFakeHTTPServer(t *testing.T) *httptest.Server {
	t.Helper()
	mock := coreadapter.NewMockAdapter()
	mux := http.NewServeMux()

	writeJSON := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}

	// ────────── workspaces ──────────
	mux.HandleFunc("/v1/workspaces", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			items, _ := mock.ListWorkspaces(r.Context())
			writeJSON(w, http.StatusOK, items)
		case http.MethodPost:
			var req contractv1.WorkspaceCreate
			_ = json.NewDecoder(r.Body).Decode(&req)
			ws, _ := mock.CreateWorkspace(r.Context(), req)
			writeJSON(w, http.StatusOK, ws)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/v1/workspaces/", func(w http.ResponseWriter, r *http.Request) {
		// /v1/workspaces/:id / /v1/workspaces/:id/config
		id := strings.TrimPrefix(r.URL.Path, "/v1/workspaces/")
		if strings.HasSuffix(id, "/config") {
			id = strings.TrimSuffix(id, "/config")
			if r.Method == http.MethodPatch {
				var body struct{ Allowlist, Denylist []string }
				_ = json.NewDecoder(r.Body).Decode(&body)
				ws, _ := mock.UpdateConfigWorkspace(r.Context(), id, body.Allowlist, body.Denylist)
				writeJSON(w, http.StatusOK, ws)
				return
			}
		}
		ws, err := mock.GetWorkspace(r.Context(), id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, ws)
	})

	// ────────── index-jobs ──────────
	mux.HandleFunc("/v1/index-jobs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			jobs, _ := mock.ListActiveIndexJobs(r.Context())
			writeJSON(w, http.StatusOK, jobs)
		case http.MethodPost:
			var body struct{ WorkspaceID string `json:"workspace_id"` }
			_ = json.NewDecoder(r.Body).Decode(&body)
			j, _ := mock.TriggerIndex(r.Context(), body.WorkspaceID)
			writeJSON(w, http.StatusOK, j)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/v1/index-jobs/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/v1/index-jobs/")
		if strings.HasSuffix(path, "/cancel") {
			id := strings.TrimSuffix(path, "/cancel")
			if err := mock.CancelIndex(r.Context(), id); err != nil {
				w.WriteHeader(http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusOK)
			return
		}
		// conformance 测试 sentinel：path 含 'nonexistent' 视为 not-found（HTTP 404
		// → ErrNotFound sentinel mapping）；mock 总返成功不模拟 not-found，故 fake
		// server 在此显式映射 — reviewer PR #57 FIX-1 backlog 守门 error codes 语义
		if strings.Contains(path, "nonexistent") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		j, err := mock.GetIndexJob(r.Context(), path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, j)
	})

	// ────────── search ──────────
	mux.HandleFunc("/v1/search", func(w http.ResponseWriter, r *http.Request) {
		var req contractv1.SearchRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		result, trace, _ := mock.Search(r.Context(), req)
		writeJSON(w, http.StatusOK, map[string]any{"result": result, "trace": trace})
	})
	mux.HandleFunc("/v1/search/", func(w http.ResponseWriter, r *http.Request) {
		// /v1/search/:query_id/trace
		path := strings.TrimPrefix(r.URL.Path, "/v1/search/")
		if !strings.HasSuffix(path, "/trace") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		queryID := strings.TrimSuffix(path, "/trace")
		t, _ := mock.GetRetrievalTrace(r.Context(), queryID)
		writeJSON(w, http.StatusOK, t)
	})

	// ────────── source-chunks ──────────
	mux.HandleFunc("/v1/source-chunks/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/v1/source-chunks/")
		c, err := mock.GetSourceChunk(r.Context(), id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, c)
	})

	// ────────── memory ──────────
	mux.HandleFunc("/v1/memory", func(w http.ResponseWriter, r *http.Request) {
		// 简化：ListMemory 取 query scope
		items, _ := mock.ListMemory(r.Context(), contractv1.AgentScope{
			AgentID:   r.URL.Query().Get("agent_id"),
			Scope:     r.URL.Query().Get("scope"),
			Namespace: r.URL.Query().Get("namespace"),
		})
		writeJSON(w, http.StatusOK, items)
	})
	mux.HandleFunc("/v1/memory/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/v1/memory/")
		// /v1/memory/:id / :id/pin / :id/deprecate / :id/soft-delete
		var id, action string
		if i := strings.LastIndex(path, "/"); i >= 0 {
			id = path[:i]
			action = path[i+1:]
		} else {
			id = path
		}
		switch action {
		case "pin":
			if err := mock.PinMemory(r.Context(), id); err != nil {
				w.WriteHeader(http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusOK)
		case "deprecate":
			if err := mock.DeprecateMemory(r.Context(), id); err != nil {
				w.WriteHeader(http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusOK)
		case "soft-delete":
			if err := mock.SoftDeleteMemory(r.Context(), id); err != nil {
				w.WriteHeader(http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			m, err := mock.GetMemory(r.Context(), path)
			if err != nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			writeJSON(w, http.StatusOK, m)
		}
	})

	// ────────── eval-runs ──────────
	mux.HandleFunc("/v1/eval-runs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var req contractv1.EvalRunCreate
			_ = json.NewDecoder(r.Body).Decode(&req)
			run, _ := mock.TriggerEvalRun(r.Context(), req)
			writeJSON(w, http.StatusOK, run)
		case http.MethodGet:
			// v0.8 P1 #4 list endpoint
			q := r.URL.Query()
			filter := contractv1.ListEvalRunsFilter{
				WorkspaceID: q.Get("workspace_id"),
				Status:      q.Get("status"),
			}
			if v := q.Get("limit"); v != "" {
				if n, err := strconv.Atoi(v); err == nil {
					filter.Limit = n
				}
			}
			runs, _ := mock.ListEvalRuns(r.Context(), filter)
			writeJSON(w, http.StatusOK, runs)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/v1/eval-runs/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/v1/eval-runs/")
		run, err := mock.GetEvalRun(r.Context(), id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, run)
	})

	// ────────── observability + health ──────────
	mux.HandleFunc("/v1/observability/events", func(w http.ResponseWriter, r *http.Request) {
		ch, _ := mock.StreamObservability(r.Context())
		events := make([]contractv1.ObservabilityEvent, 0)
		for ev := range ch {
			events = append(events, ev)
			if len(events) >= 100 { // 防 infinite mock heartbeat
				break
			}
		}
		writeJSON(w, http.StatusOK, events)
	})
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("detailed") == "true" {
			// v0.8 P2 #7 ADR-020 detailed health
			h, _ := mock.GetDetailedHealth(r.Context())
			writeJSON(w, http.StatusOK, h)
			return
		}
		h, _ := mock.Health(r.Context())
		writeJSON(w, http.StatusOK, h)
	})

	// ────────── ContextForge v0.8 add-only endpoints ──────────

	// v0.8 P1 #3 chunks stats
	mux.HandleFunc("/v1/stats/chunks", func(w http.ResponseWriter, r *http.Request) {
		s, _ := mock.GetChunkStats(r.Context(), r.URL.Query().Get("workspace_id"))
		writeJSON(w, http.StatusOK, s)
	})

	// v0.8 P1 #5 recent queries
	mux.HandleFunc("/v1/queries", func(w http.ResponseWriter, r *http.Request) {
		limit := 0
		if v := r.URL.Query().Get("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				limit = n
			}
		}
		rows, _ := mock.ListQueries(r.Context(), limit)
		writeJSON(w, http.StatusOK, rows)
	})

	return httptest.NewServer(mux)
}
