// Package httpapi 是 console-api 的 BFF HTTP 编排层（task-1.3 §5.3）。
//
// D1（ADR-001）：BFF 仅编排不重处理 —— 所有 Core 访问只经
// coreadapter.CoreAdapter 唯一边界（依赖注入 NewRouter，便于单测注入替身），
// 不在本层重实现 Core 算法、不绕过 adapter 直连 Core 内部。
// D4（ADR-004）：对前端用 REST + OpenAPI 契约（OpenAPI 文档经端点暴露）；
// v1.0 实时通道用 SSE（task-2.2 §5.3 `/api/v1/events`）。
// D5（ADR-005，task-2.1）：安全默认收敛 — 全局 CORS deny-all / /api/v1/*
// 走 AuthMiddleware（Bearer token + ?token= query + cookie 三路径，subtle 防
// timing）+ ReadonlyMiddleware；/healthz /openapi.json 不走 token。
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/jobs"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// NewRouter 装配 console-api BFF 的 gin engine（task-1.3 §5.3 + task-2.1
// §5.3 + task-2.2 §5.3 + task-3.1 §5.3）：依赖注入 coreadapter.CoreAdapter +
// security.Config + token + observability.Hub + observability.HealthProbe +
// jobs.Service。中间件挂载顺序：
//
//   - gin.Recovery 全局兜底 panic
//   - CORSMiddleware 全局（默认 deny-all，命中白名单回写 origin）
//   - /healthz /openapi.json 公开端点（不走 token）
//   - /api/v1/* 路由组：AuthMiddleware（Bearer/?token=query/cookie）+ ReadonlyMiddleware
//   - /api/v1/events SSE 长连接（task-2.2 AC4 单向 server push）
//   - /api/v1/health/core probe-based 健康检查（task-2.2 AC2，替换 task-1.3
//     直读 adapter.Health 为 probe.Snapshot；路径不变避免破坏 caller）
//   - /api/v1/jobs/* jobs 编排（task-3.1 AC1-AC6；cancel 路由内层挂
//     ConfirmMiddleware 双因子）
//
// 后续 feature route 挂在 `api := r.Group("/api/v1")` 之下，自动继承 Auth +
// Readonly；破坏性路由额外挂 security.ConfirmMiddleware 实现双因子确认。
//
// R5 边界注（task-3.1 §5.3）：NewRouter 签名第三次扩展自 task-2.2（jobsSvc
// 注入；/api/v1/jobs/* 5 端点 + cancel 双因子），由 task-3.1 §3 "装配点修改"
// 明示授权；task-1.3 §10 下游影响已注明"Phase 2-3+ 在本 BFF 骨架上挂载，不重
// 写骨架"。
func NewRouter(
	adapter coreadapter.CoreAdapter,
	secCfg *security.Config,
	token string,
	hub *observability.Hub,
	probe *observability.HealthProbe,
	jobsSvc *jobs.Service,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(security.CORSMiddleware(secCfg))

	// AC1 (task-1.3)：存活/就绪探针，公开端点（不走 token；AuthMiddleware 白名单兜底）。
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "console-api"})
	})

	// AC2 (task-1.3)：OpenAPI 3.0 契约文档（D4 REST+OpenAPI），同样公开。
	r.GET("/openapi.json", func(c *gin.Context) {
		spec, err := openAPIJSON()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "openapi generation failed"})
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", spec)
	})

	// task-2.1 AC2/AC3：/api/v1/* 走完整安全链（Auth → Readonly）。
	// 后续 feature route 挂这里继承中间件链；破坏性路由加挂 ConfirmMiddleware。
	api := r.Group("/api/v1")
	api.Use(security.AuthMiddleware(secCfg, token))
	api.Use(security.ReadonlyMiddleware(secCfg))

	// task-2.2 AC4：SSE 长连接（v1.0 实时通道，单向 server push）。
	api.GET("/events", observability.SSEHandler(hub))

	// task-2.2 AC2/AC5 + task-1.3 AC3/AC5（替换为 probe-based）：经 probe 缓存
	// 返 HealthState snapshot；probe 内部周期性经 coreadapter.CoreAdapter.Health
	// 探 Core（D1 唯一边界仍兑现，handler 不直调 adapter，避免每次请求都打 Core）。
	api.GET("/health/core", observability.HealthHandler(probe))

	// task-3.1 AC1-AC6：jobs 编排（POST /jobs + POST :id/retry + GET /jobs +
	// GET /jobs/:id + POST /jobs/:id/cancel）。cancel 子 group 内挂
	// ConfirmMiddleware 双因子（X-Confirm:yes header + ?confirm=true query 412）。
	// 详见 internal/jobs/handler.go:RegisterRoutes。
	jobs.RegisterRoutes(api, jobsSvc, secCfg)

	// 编译期断言：adapter 参数在 NewRouter 内不直接用（task-2.2 后 health 路由
	// 经 probe-based，adapter 已由 main.go 注入 probe + jobsSvc 内部）；保留参数
	// 是为后续 feature route（search / memory / eval）直接经 adapter 取数所需，
	// 不破坏 caller 期望。
	_ = adapter

	return r
}
