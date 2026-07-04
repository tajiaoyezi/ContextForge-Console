// Package platform_test 覆盖 v8_handlers.go 三个 v0.8 ack passthrough endpoint。
//
// 守门点：
//   - GET /api/v1/stats/chunks         → 200 + GetChunkStats 透传；adapter err → 502
//   - GET /api/v1/queries              → limit 解析三态（缺省/合法/非法静默降级→0）；
//                                        nil → [] 归一化让前端 Zod 不 fail；err → 502
//   - GET /api/v1/health/core/detailed → 200 + GetDetailedHealth 透传；err → 502
//
// handler 是 ADR-001 D1 极薄 BFF（直接 call adapter，错误经 BadGateway 透传），
// 本测守 limit 解析 + nil 归一化等 BFF 仅有的本地逻辑分支 + 边界透传正确性。
package platform_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/platform"
)

func init() { gin.SetMode(gin.TestMode) }

// errAdapter 覆写三个 v0.8 方法全部返 err，用于验证 502 透传分支。
type errAdapter struct {
	*coreadapter.MockAdapter
	err error
}

func (a *errAdapter) GetChunkStats(ctx context.Context, workspaceID string) (contractv1.ChunksStats, error) {
	return contractv1.ChunksStats{}, a.err
}
func (a *errAdapter) ListQueries(ctx context.Context, limit int) ([]contractv1.QueryRecord, error) {
	return nil, a.err
}
func (a *errAdapter) GetDetailedHealth(ctx context.Context) (contractv1.CoreHealth, error) {
	return contractv1.CoreHealth{}, a.err
}

var _ coreadapter.CoreAdapter = (*errAdapter)(nil)

// nilQueriesAdapter 覆写 ListQueries 返 (nil, nil)，验证 BFF nil → [] 归一化。
type nilQueriesAdapter struct {
	*coreadapter.MockAdapter
}

func (a *nilQueriesAdapter) ListQueries(ctx context.Context, limit int) ([]contractv1.QueryRecord, error) {
	return nil, nil
}

var _ coreadapter.CoreAdapter = (*nilQueriesAdapter)(nil)

// queriesLimitAdapter 记录 ListQueries 收到的 limit 参数（验证 query string 解析三态）。
type queriesLimitAdapter struct {
	*coreadapter.MockAdapter
	lastLimit int
	limitSeen bool
}

func (a *queriesLimitAdapter) ListQueries(ctx context.Context, limit int) ([]contractv1.QueryRecord, error) {
	a.lastLimit = limit
	a.limitSeen = true
	return a.MockAdapter.ListQueries(ctx, limit)
}

var _ coreadapter.CoreAdapter = (*queriesLimitAdapter)(nil)

// helper —— 起只挂 platform.RegisterV8Routes 的极薄 router（不挂 Auth/Readonly 中间件，
// 仅测 handler 行为；中间件链由 httpapi/router_test.go 覆盖）。
func newPlatformRouter(adapter coreadapter.CoreAdapter) *gin.Engine {
	r := gin.New()
	api := r.Group("/api/v1")
	platform.RegisterV8Routes(api, adapter)
	return r
}

func doGet(r *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// ────────── chunkStatsHandler ──────────

func TestChunkStatsHandlerReturnsMockData(t *testing.T) {
	r := newPlatformRouter(coreadapter.NewMockAdapter())
	rec := doGet(r, "/api/v1/stats/chunks")

	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	var got contractv1.ChunksStats
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response 非 ChunksStats：%v body=%s", err, rec.Body.String())
	}
	if got.Total != 12345 || got.TodayDelta != 234 {
		t.Fatalf("ChunksStats 字段不对：got=%+v（期望 Total=12345 TodayDelta=234）", got)
	}
}

func TestChunkStatsHandlerAcceptsWorkspaceID(t *testing.T) {
	// workspace_id query 透传到 adapter（mock 不区分 ws，仅验证不报错）
	r := newPlatformRouter(coreadapter.NewMockAdapter())
	rec := doGet(r, "/api/v1/stats/chunks?workspace_id=ws-mock-1")
	if rec.Code != http.StatusOK {
		t.Fatalf("带 workspace_id 期望 200，实际 %d", rec.Code)
	}
}

func TestChunkStatsHandlerAdapterErrReturns502(t *testing.T) {
	r := newPlatformRouter(&errAdapter{
		MockAdapter: coreadapter.NewMockAdapter(),
		err:         errors.New("core chunks stats failed"),
	})
	rec := doGet(r, "/api/v1/stats/chunks")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("adapter err 期望 502，实际 %d body=%s", rec.Code, rec.Body.String())
	}
}

// ────────── recentQueriesHandler ──────────

func TestRecentQueriesHandlerReturnsRows(t *testing.T) {
	r := newPlatformRouter(coreadapter.NewMockAdapter())
	rec := doGet(r, "/api/v1/queries")

	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	var got []contractv1.QueryRecord
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response 非 QueryRecord 数组：%v body=%s", err, rec.Body.String())
	}
	if len(got) != 2 {
		t.Fatalf("期望 mock 返 2 条 QueryRecord，实际 %d", len(got))
	}
}

func TestRecentQueriesHandlerLimitParsing(t *testing.T) {
	cases := []struct {
		name      string
		query     string
		wantLimit int
	}{
		{"缺省 limit → 0", "", 0},
		{"合法数字 → 透传", "?limit=10", 10},
		{"非法值 → 静默降级为 0（不 400）", "?limit=abc", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			adapter := &queriesLimitAdapter{MockAdapter: coreadapter.NewMockAdapter()}
			r := newPlatformRouter(adapter)
			rec := doGet(r, "/api/v1/queries"+tc.query)

			if rec.Code != http.StatusOK {
				t.Fatalf("期望 200（非法 limit 不应 400），实际 %d body=%s", rec.Code, rec.Body.String())
			}
			if !adapter.limitSeen {
				t.Fatalf("adapter.ListQueries 未被调用")
			}
			if adapter.lastLimit != tc.wantLimit {
				t.Fatalf("limit 解析：query=%q 期望 adapter 收到 %d，实际 %d",
					tc.query, tc.wantLimit, adapter.lastLimit)
			}
		})
	}
}

func TestRecentQueriesHandlerNormalizesNilToEmptyArray(t *testing.T) {
	// BFF 唯一本地逻辑：adapter 返 nil 时响应 body 必须是 [] 而非 null（防前端 Zod fail）
	r := newPlatformRouter(&nilQueriesAdapter{MockAdapter: coreadapter.NewMockAdapter()})
	rec := doGet(r, "/api/v1/queries")

	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if body == "null" {
		t.Fatalf("nil 归一化失败：body 为字面 null（应 为 []）")
	}
	var got []contractv1.QueryRecord
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("body 非合法 JSON 数组：%v body=%s", err, body)
	}
	if len(got) != 0 {
		t.Fatalf("期望归一化后空数组，实际 %d 条", len(got))
	}
}

func TestRecentQueriesHandlerAdapterErrReturns502(t *testing.T) {
	r := newPlatformRouter(&errAdapter{
		MockAdapter: coreadapter.NewMockAdapter(),
		err:         errors.New("core queries failed"),
	})
	rec := doGet(r, "/api/v1/queries")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("adapter err 期望 502，实际 %d body=%s", rec.Code, rec.Body.String())
	}
}

// ────────── detailedHealthHandler ──────────

func TestDetailedHealthHandlerReturnsFiveComponents(t *testing.T) {
	r := newPlatformRouter(coreadapter.NewMockAdapter())
	rec := doGet(r, "/api/v1/health/core/detailed")

	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d body=%s", rec.Code, rec.Body.String())
	}
	var got contractv1.CoreHealth
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response 非 CoreHealth：%v body=%s", err, rec.Body.String())
	}
	if len(got.Components) != 5 {
		t.Fatalf("期望 5 链路 Components，实际 %d", len(got.Components))
	}
	for name := range got.Components {
		if got.Components[name].Status != "healthy" {
			t.Fatalf("链路 %s status 非 healthy：%s", name, got.Components[name].Status)
		}
	}
}

func TestDetailedHealthHandlerAdapterErrReturns502(t *testing.T) {
	r := newPlatformRouter(&errAdapter{
		MockAdapter: coreadapter.NewMockAdapter(),
		err:         errors.New("core detailed health failed"),
	})
	rec := doGet(r, "/api/v1/health/core/detailed")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("adapter err 期望 502，实际 %d body=%s", rec.Code, rec.Body.String())
	}
}
