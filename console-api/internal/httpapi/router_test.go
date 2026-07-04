package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/eval"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/httpapi"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/jobs"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/memory"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

func init() { gin.SetMode(gin.TestMode) }

// testToken 是 task-1.3 router 单测共用 token；task-2.1 NewRouter 签名扩展后
// /api/v1/* 路由需 Bearer 才过 AuthMiddleware（白名单 /healthz /openapi.json 跳过）。
const testToken = "test-token-router-1.3"

// newTestRouter 注入 default secure.Config（CORSOrigins nil deny-all / Readonly false /
// PreviewEnabled false）+ testToken + task-2.2 装配的 hub + probe（probe.Step
// prime 一次，让 /api/v1/health/core 返 status=online；hub 用 1h ticker 关掉
// mock-heartbeat noise）— 保留 task-1.3 / task-2.1 业务期望，task-2.2 装配点
// 修改透明绕过。
//
// 注：本 helper 内建的 hub/probe 不调 cancel（测试进程退出时 GC 自然回收
// goroutine；router_test 是黑盒测试，每个测试独立 router 实例，无 hub
// 共享）。
func newTestRouter(adapter coreadapter.CoreAdapter) *gin.Engine {
	ctx := context.Background()
	hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
	probe := observability.NewHealthProbe(adapter, time.Hour, 3)
	probe.Step(ctx) // prime 一次让 Status=online + LastSuccess 填（保留 task-1.3 业务期望）
	// task-3.1 装配：jobsSvc 由 NewRouter 注入；router_test 用 InMemoryJobsStore +
	// 长 ReconcileInterval 避 reconciler tick noise（router_test 只验路由装配
	// 一致性，不测 reconcile 逻辑 — 后者由 internal/jobs/jobs_test 覆盖）。
	jobsStore := store.NewInMemoryJobsStore()
	jobsCfg := &jobs.Config{ReconcileInterval: time.Hour, HeartbeatTTL: time.Minute}
	jobsSvc := jobs.NewService(adapter, jobsStore, hub, jobsCfg)
	// task-5.1 §5.3 第五次扩 memSvc：InMemoryMemoryOpsStore + memory.NewService
	// 装配（router_test 只验路由装配一致性，不测 memory 业务逻辑 — 后者由
	// internal/memory/memory_test 覆盖）。
	memOpsStore := store.NewInMemoryMemoryOpsStore()
	memSvc := memory.NewService(adapter, memOpsStore, hub)
	// task-6.1 §5.3 第六次扩 evalSvc：InMemoryEvalRunsStore + eval.NewService
	// 装配（router_test 只验路由装配一致性，不测 eval 业务逻辑 — 后者由
	// internal/eval/eval_test 覆盖）。
	evalRunsStore := store.NewInMemoryEvalRunsStore()
	evalCfg := &eval.Config{DefaultRecentN: 5, MaxRecentN: 50, ProgressPollInterval: time.Hour}
	evalSvc := eval.NewService(adapter, evalRunsStore, hub, evalCfg)
	// task-7.2 §5.3 第七次扩 aggregator：observability.NewAggregator
	// 装配（router_test 只验路由装配一致性；不测 aggregator 业务逻辑 — 后者
	// 由 internal/observability 单测覆盖）。
	aggregator := observability.NewAggregator(hub, &observability.AggConfig{Buffer: 10, TTL: time.Minute})
	return httpapi.NewRouter(adapter, &security.Config{}, testToken, hub, probe, jobsSvc, memSvc, evalSvc, aggregator)
}

func doGET(t *testing.T, r *gin.Engine, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// authedGET 同 doGET，额外带 Bearer testToken — 用于走 /api/v1/* AuthMiddleware
// 校验的端点（task-1.3 业务 AC 不变，安全收敛只在凭据层加约束）。
func authedGET(t *testing.T, r *gin.Engine, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+testToken)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// SCEN-1.3.1 / AC1
func TestRouter(t *testing.T) {
	t.Run("TEST-1.3.1: GET /healthz 200 且 status=ok", func(t *testing.T) {
		r := newTestRouter(coreadapter.NewMockAdapter())
		rec := doGET(t, r, "/healthz")
		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d，body=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("/healthz body 非 JSON: %v (%s)", err, rec.Body.String())
		}
		if body["status"] != "ok" {
			t.Fatalf("期望 status=ok，实际 body=%v", body)
		}
	})

	// SCEN-1.3.2 / AC2
	t.Run("TEST-1.3.2: GET /openapi.json 200 且为合法 OpenAPI 3.0 文档", func(t *testing.T) {
		r := newTestRouter(coreadapter.NewMockAdapter())
		rec := doGET(t, r, "/openapi.json")
		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("期望 Content-Type application/json，实际 %q", ct)
		}
		// 通用 JSON 形态断言（不耦合 kin-openapi 内部 API）
		var raw map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("openapi.json 非 JSON: %v", err)
		}
		ver, _ := raw["openapi"].(string)
		if !strings.HasPrefix(ver, "3.0") {
			t.Fatalf("期望 openapi 3.0.x，实际 %q", ver)
		}
		info, _ := raw["info"].(map[string]any)
		if info == nil || info["title"] == "" || info["title"] == nil {
			t.Fatalf("期望 info.title 非空，实际 info=%v", info)
		}
		paths, _ := raw["paths"].(map[string]any)
		if _, ok := paths["/healthz"]; !ok {
			t.Fatalf("期望 paths 含 /healthz，实际 paths keys=%v", paths)
		}
		// 强断言：kin-openapi 能加载并校验为合法 OpenAPI 3 文档
		doc, err := openapi3.NewLoader().LoadFromData(rec.Body.Bytes())
		if err != nil {
			t.Fatalf("kin-openapi 加载失败: %v", err)
		}
		if err := doc.Validate(context.Background()); err != nil {
			t.Fatalf("OpenAPI 文档校验失败: %v", err)
		}
	})

	// SCEN-1.3.3 / AC3（task-2.2 装配后语义微调：响应 body 由 contractv1.CoreHealth
	// 改为 observability.HealthState；handler 不再每次请求都调 adapter.Health，
	// 而是返 probe 缓存的 Snapshot — 但 D1 唯一边界仍兑现，probe 内部经
	// adapter.Health 探 Core，详见 TEST-1.3.5。）
	t.Run("TEST-1.3.3: GET /api/v1/health/core 经 probe-based HealthState（task-2.2 替换 task-1.3 直读 handler）", func(t *testing.T) {
		r := newTestRouter(coreadapter.NewMockAdapter())
		rec := authedGET(t, r, "/api/v1/health/core")
		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d，body=%s", rec.Code, rec.Body.String())
		}
		var snap observability.HealthState
		if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
			t.Fatalf("body 非 HealthState JSON: %v (%s)", err, rec.Body.String())
		}
		// newTestRouter 内 probe.Step prime 一次 → Status=online
		if snap.Status != "online" {
			t.Fatalf("期望 status=online（newTestRouter prime 后），实际 %q", snap.Status)
		}
		if snap.LastSuccess.IsZero() {
			t.Fatal("期望 last_success 非零（prime 后填）")
		}
	})

	// SCEN-1.3.4 / AC4（task-3.2 加 4 个 /api/v1/workspaces/* 端点 → 13 条路由）
	t.Run("TEST-1.3.4: NewRouter 返回非 nil *gin.Engine 且注册 13 条路由（task-3.2 加 4 个 /api/v1/workspaces/*）", func(t *testing.T) {
		var r *gin.Engine = newTestRouter(coreadapter.NewMockAdapter())
		if r == nil {
			t.Fatal("NewRouter 返回 nil *gin.Engine")
		}
		want := map[string]bool{
			"GET /healthz":                              false,
			"GET /openapi.json":                         false,
			"GET /api/v1/health/core":                   false,
			"GET /api/v1/events":                        false, // task-2.2 §5.3 SSE 端点
			"POST /api/v1/jobs":                         false, // task-3.1 §5.3 create
			"POST /api/v1/jobs/:id/cancel":              false, // task-3.1 §5.3 cancel (+ ConfirmMiddleware)
			"POST /api/v1/jobs/:id/retry":               false, // task-3.1 §5.3 retry
			"GET /api/v1/jobs":                          false, // task-3.1 §5.3 list
			"GET /api/v1/jobs/:id":                      false, // task-3.1 §5.3 get
			"GET /api/v1/workspaces":                    false, // task-3.2 §5.3 list
			"POST /api/v1/workspaces":                   false, // task-3.2 §5.3 create (+ security.WorkspaceAllowed)
			"GET /api/v1/workspaces/:id":                false, // task-3.2 §5.3 get
			"PATCH /api/v1/workspaces/:id/config":       false, // task-3.2 §5.3 update config (+ ConfirmMiddleware)
		}
		for _, ri := range r.Routes() {
			key := ri.Method + " " + ri.Path
			if _, ok := want[key]; ok {
				want[key] = true
			}
		}
		for k, seen := range want {
			if !seen {
				t.Fatalf("期望已注册路由 %q，实际 Routes=%v", k, r.Routes())
			}
		}
	})

	// SCEN-1.3.5 / AC5（task-2.2 装配后语义微调：handler 不直调 adapter.Health；
	// probe 内部经 adapter.Health 探，D1 唯一边界仍兑现 — 单 prime 调用证据 +
	// handler 后调用计数不增证据二段验。）
	t.Run("TEST-1.3.5: BFF 仅编排——handler 不直调 adapter.Health（task-2.2 改 probe-based 缓存），探针经唯一边界经 adapter.Health 探 Core", func(t *testing.T) {
		spy := &spyAdapter{MockAdapter: coreadapter.NewMockAdapter()}
		r := newTestRouter(spy) // 内部 probe.Step prime 一次 → spy.healthCalls 自 0 → 1
		primeCalls := spy.healthCalls
		if primeCalls < 1 {
			t.Fatalf("期望 newTestRouter prime 后 spy.healthCalls ≥ 1（probe 经 adapter.Health 探 Core），实际 %d", primeCalls)
		}
		rec := authedGET(t, r, "/api/v1/health/core")
		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d", rec.Code)
		}
		// 关键：task-2.2 后 handler 经 probe.Snapshot 返缓存，不直调 adapter.Health
		if spy.healthCalls != primeCalls {
			t.Fatalf("task-2.2 后 handler 应经 probe.Snapshot 缓存（不每次打 adapter），期望 spy.healthCalls 不增（%d → %d）", primeCalls, spy.healthCalls)
		}
	})
}

// TestOpenAPICoversAllRoutes（B2 守门）：NewRouter 注册的每条业务路由必须 1:1
// 出现在 OpenAPI Paths 里。防 openapi.go 与 router.go 漂移（Phase 1 骨架残留的
// 3 paths 漂移就是缺这个对账测试导致）。
//
// 路径参数规范化：gin 注册 /api/v1/jobs/:id，OpenAPI 用 /api/v1/jobs/{id}；
// 对账时把 :param 替换成 {param} 再比较。跳过 /debug/* 等非业务路由。
func TestOpenAPICoversAllRoutes(t *testing.T) {
	r := newTestRouter(coreadapter.NewMockAdapter())

	// 从 /openapi.json 端点拿 OpenAPI 文档（端点已 marshalled + reloaded，
	// ref 全部解析；比直接调未导出的 openAPIDoc 更贴近生产行为）
	rec := doGET(t, r, "/openapi.json")
	if rec.Code != http.StatusOK {
		t.Fatalf("/openapi.json 期望 200，实际 %d", rec.Code)
	}
	doc, err := openapi3.NewLoader().LoadFromData(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("加载 OpenAPI 失败: %v", err)
	}

	// gin :param → OpenAPI {param}
	normalize := func(path string) string {
		out := make([]byte, 0, len(path))
		inParam := false
		for i := 0; i < len(path); i++ {
			c := path[i]
			switch {
			case c == ':':
				out = append(out, '{')
				inParam = true
			case c == '/' && inParam:
				out = append(out, '}')
				out = append(out, c)
				inParam = false
			case i == len(path)-1 && inParam:
				out = append(out, c, '}')
			default:
				out = append(out, c)
			}
		}
		return string(out)
	}

	missing := []string{}
	for _, ri := range r.Routes() {
		path := normalize(ri.Path)
		// 跳过非业务路由（gin debug/pprof 等不存在于本 router，但防御性跳过）
		if strings.HasPrefix(path, "/debug") || strings.HasPrefix(path, "/pprof") {
			continue
		}
		item := doc.Paths.Find(path)
		if item == nil {
			missing = append(missing, ri.Method+" "+path)
			continue
		}
		// 确认 method 也存在
		op := opByMethod(item, ri.Method)
		if op == nil {
			missing = append(missing, ri.Method+" "+path+" (path 存在但 method 缺)")
		}
	}
	if len(missing) > 0 {
		t.Fatalf("OpenAPI 文档缺以下已注册路由（openapi.go 与 router.go 漂移）：\n  %s\n"+
			"提示：在 openapi.go 的对应 addXxxRoutes 补齐 AddOperation 调用", strings.Join(missing, "\n  "))
	}
}

// opByMethod 从 PathItem 按 HTTP method 取 Operation。
func opByMethod(item *openapi3.PathItem, method string) *openapi3.Operation {
	switch method {
	case http.MethodGet:
		return item.Get
	case http.MethodPost:
		return item.Post
	case http.MethodPut:
		return item.Put
	case http.MethodPatch:
		return item.Patch
	case http.MethodDelete:
		return item.Delete
	}
	return nil
}

// spyAdapter 内嵌 *MockAdapter（提升其余 CoreAdapter 方法），仅覆写 Health 计数，
// 证明 BFF 经 coreadapter 唯一边界取数、不绕过、不在 BFF 重实现（AC5 / D1）。
type spyAdapter struct {
	*coreadapter.MockAdapter
	healthCalls int
}

func (s *spyAdapter) Health(ctx context.Context) (contractv1.CoreHealth, error) {
	s.healthCalls++
	return s.MockAdapter.Health(ctx)
}

// 编译期断言：spyAdapter 满足唯一边界接口（与生产注入同型）。
var _ coreadapter.CoreAdapter = (*spyAdapter)(nil)
