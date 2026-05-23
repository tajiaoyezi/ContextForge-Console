package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/httpapi"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

func init() { gin.SetMode(gin.TestMode) }

// testToken 是 task-1.3 router 单测共用 token；task-2.1 NewRouter 签名扩展后
// /api/v1/* 路由需 Bearer 才过 AuthMiddleware（白名单 /healthz /openapi.json 跳过）。
const testToken = "test-token-router-1.3"

// newTestRouter 注入 default secure.Config（CORSOrigins nil deny-all / Readonly false /
// PreviewEnabled false）+ testToken — 保留 task-1.3 业务期望，新增的安全收敛只
// 影响 /api/v1/* 路径的访问凭据要求。
func newTestRouter(adapter coreadapter.CoreAdapter) *gin.Engine {
	return httpapi.NewRouter(adapter, &security.Config{}, testToken)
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

	// SCEN-1.3.3 / AC3
	t.Run("TEST-1.3.3: GET /api/v1/health/core 经 coreadapter(Mock) 空链路连通", func(t *testing.T) {
		r := newTestRouter(coreadapter.NewMockAdapter())
		rec := authedGET(t, r, "/api/v1/health/core")
		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d，body=%s", rec.Code, rec.Body.String())
		}
		var h contractv1.CoreHealth
		if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
			t.Fatalf("body 非 CoreHealth JSON: %v (%s)", err, rec.Body.String())
		}
		if h.Status != "healthy" {
			t.Fatalf("期望 Mock CoreHealth.status=healthy，实际 %q", h.Status)
		}
		if h.ContractVersion != "v1" {
			t.Fatalf("期望 contract_version=v1，实际 %q", h.ContractVersion)
		}
	})

	// SCEN-1.3.4 / AC4
	t.Run("TEST-1.3.4: NewRouter 返回非 nil *gin.Engine 且注册 3 条路由", func(t *testing.T) {
		var r *gin.Engine = newTestRouter(coreadapter.NewMockAdapter())
		if r == nil {
			t.Fatal("NewRouter 返回 nil *gin.Engine")
		}
		want := map[string]bool{
			"GET /healthz":            false,
			"GET /openapi.json":       false,
			"GET /api/v1/health/core": false,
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

	// SCEN-1.3.5 / AC5
	t.Run("TEST-1.3.5: BFF 仅编排——/api/v1/health/core 恰经 adapter.Health 取数", func(t *testing.T) {
		spy := &spyAdapter{MockAdapter: coreadapter.NewMockAdapter()}
		r := newTestRouter(spy)
		rec := authedGET(t, r, "/api/v1/health/core")
		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d", rec.Code)
		}
		if spy.healthCalls != 1 {
			t.Fatalf("期望 handler 恰调 adapter.Health 1 次（仅编排经唯一边界），实际 %d 次", spy.healthCalls)
		}
	})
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
