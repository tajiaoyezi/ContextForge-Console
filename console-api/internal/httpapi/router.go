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
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/eval"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/jobs"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/memory"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/platform"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/search"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/workspace"
)

// NewRouter 装配 console-api BFF 的 gin engine（task-1.3 §5.3 + task-2.1
// §5.3 + task-2.2 §5.3 + task-3.1 §5.3 + task-3.2 §5.3 + task-5.1 §5.3）：
// 依赖注入 coreadapter.CoreAdapter + security.Config + token +
// observability.Hub + observability.HealthProbe + jobs.Service +
// memory.Service（task-5.1 第五次扩 — 详见下方 R5 边界注）。中间件挂载顺序：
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
//   - /api/v1/workspaces/* workspace BFF（task-3.2 AC1-AC5；
//     CreateHandler 内 security.WorkspaceAllowed 服务端 root_path 白名单 enforce；
//     PATCH /:id/config 子 group 挂 ConfirmMiddleware 双因子改 workspace 内
//     文件 glob 索引规则 — D5 两概念正交语义辨明）
//   - /api/v1/memory/* + /api/v1/memory-ops/* memory 治理（task-5.1 AC1-AC6；
//     list/get/pin/history 不挂 ConfirmMiddleware；deprecate / soft-delete
//     破坏性子 group 挂 ConfirmMiddleware 双因子 — 详见 memory.RegisterRoutes）
//
// 后续 feature route 挂在 `api := r.Group("/api/v1")` 之下，自动继承 Auth +
// Readonly；破坏性路由额外挂 security.ConfirmMiddleware 实现双因子确认。
//
// R5 边界注（task-5.1 §5.3 第五次扩）：task-3.2 §5.3 写 "NewRouter 签名**不再
// 扩展**" 是写时假设；task-5.1 §5.3 显式覆盖该约定 — 加 memSvc 为第 7 参数（
// memory 治理服务依赖注入 + 单测可注入替身，与 jobsSvc 同款 D1 唯一边界注入
// 模式）。本扩展属 task-1.3 §10 下游影响 "Phase 2-5+ 在 BFF 骨架上挂载，不
// 重写骨架" 授权范围。
func NewRouter(
	adapter coreadapter.CoreAdapter,
	secCfg *security.Config,
	token string,
	hub *observability.Hub,
	probe *observability.HealthProbe,
	jobsSvc *jobs.Service,
	memSvc *memory.Service,
	evalSvc *eval.Service,
	aggregator *observability.Aggregator,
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

	// task-3.2 AC1-AC5：workspace BFF（极薄 handler 直接代理 adapter，D1 唯一
	// 边界）。CreateHandler 内先调 security.WorkspaceAllowed(secCfg, rootPath)
	// 校验服务端 root_path 白名单（task-2.1 D5 — 不在 → 403 不调 adapter）。
	// PATCH /workspaces/:id/config 改 workspace 内文件 glob 索引规则视为破坏性
	// → 子 group 挂 ConfirmMiddleware 双因子。
	api.GET("/workspaces", workspace.ListHandler(adapter))
	api.POST("/workspaces", workspace.CreateHandler(adapter, secCfg))
	api.GET("/workspaces/:id", workspace.GetHandler(adapter))
	patchGroup := api.Group("", security.ConfirmMiddleware(secCfg))
	patchGroup.PATCH("/workspaces/:id/config", workspace.UpdateConfigHandler(adapter))

	// task-5.1 AC1-AC6：memory 治理（GET /memory + GET /memory/:id +
	// POST /memory/:id/{pin,deprecate,soft-delete} + GET /memory-ops/history）。
	// deprecate / soft-delete 破坏性子 group 内挂 ConfirmMiddleware 双因子；
	// pin / list / get / history 不挂（pin 非破坏 / 后三只读）。
	// 详见 internal/memory/handler.go:RegisterRoutes。
	memory.RegisterRoutes(api, memSvc, secCfg)

	// task-4.1 AC1-AC5：search-lab BFF（POST /search 极薄 handler 直接代理
	// adapter.Search；序列化前调 security.MaybeRedactPreview 清 ChunkTextPreview；
	// publish search_completed 给 SSE Hub。本路由注册仅扩 router.go 函数体，
	// NewRouter 签名不扩 — 复用现有 adapter + secCfg + hub 注入；不挂
	// ConfirmMiddleware（search 非破坏性）。详见 internal/search/handler.go。
	search.RegisterRoutes(api, adapter, secCfg, hub)

	// task-6.1 AC1-AC6：eval 编排（POST /eval-runs trigger + GET /eval-runs list +
	// GET /eval-runs/:id detail + GET /eval-runs/compare + GET /eval-runs/:id/cases）。
	// 不挂 ConfirmMiddleware（trigger 非破坏性，PRD §Decisions Log）；ReadonlyMiddleware
	// 拦 POST → 403 当 Readonly=true。NewRouter 签名第六次扩 — task-1.3 §10 下游
	// "Phase 2-6+ 在 BFF 骨架上挂载" 授权范围。详见 internal/eval/handler.go。
	eval.RegisterRoutes(api, evalSvc)

	// task-7.2 AC1-AC5：observability 聚合 + drilldown
	//   - GET /observability/aggregated 返 5 链路 snapshot
	//   - GET /observability/events?source=&severity=&since=&limit= 历史 rolling buffer
	//   - POST /observability/drilldown 经 trace_id/job_id/citation_id 拉关联对象
	// 不挂 ConfirmMiddleware（聚合 / drilldown 是 read，非破坏性）；SourceChunk
	// 序列化前调 security.MaybeRedactPreview 清 chunk_text_preview（D5）。
	// NewRouter 签名第七次扩 — task-1.3 §10 下游 "Phase 7+ 在骨架上挂载" 授权。
	observability.RegisterAggregatedRoutes(api, adapter, secCfg, aggregator)

	// Phase 8 ContextForge v0.8 ack：3 个 add-only passthrough endpoint
	//   - GET /stats/chunks          (P1 #3 → Dashboard "已索引块" KPI)
	//   - GET /queries               (P1 #5 → Dashboard "最近搜索查询" panel)
	//   - GET /health/core/detailed  (P2 #7 → CoreHealthCard 5 链路细分)
	// 不挂 ConfirmMiddleware (全 read)；ReadonlyMiddleware 同样 read-pass.
	// 详见 internal/platform/v8_handlers.go。
	platform.RegisterV8Routes(api, adapter)

	return r
}
