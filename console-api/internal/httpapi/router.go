// Package httpapi 是 console-api 的 BFF HTTP 编排层（task-1.3 §5.3）。
//
// D1（ADR-001）：BFF 仅编排不重处理 —— 所有 Core 访问只经
// coreadapter.CoreAdapter 唯一边界（依赖注入 NewRouter，便于单测注入替身），
// 不在本层重实现 Core 算法、不绕过 adapter 直连 Core 内部。
// D4（ADR-004）：对前端用 REST + OpenAPI 契约（OpenAPI 文档经端点暴露）。
// D5（ADR-005，task-2.1）：安全默认收敛 — 全局 CORS deny-all / /api/v1/*
// 走 AuthMiddleware（Bearer token + ?token= query + cookie 三路径，subtle 防
// timing）+ ReadonlyMiddleware；/healthz /openapi.json 不走 token。
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// NewRouter 装配 console-api BFF 的 gin engine（task-1.3 §5.3 + task-2.1 §5.3）：
// 依赖注入 coreadapter.CoreAdapter + security.Config + token。中间件挂载顺序：
//
//   - gin.Recovery 全局兜底 panic
//   - CORSMiddleware 全局（默认 deny-all，命中白名单回写 origin）
//   - /healthz /openapi.json 公开端点（不走 token）
//   - /api/v1/* 路由组：AuthMiddleware（Bearer/?token=query/cookie）+ ReadonlyMiddleware
//
// 后续 feature route 挂在 `api := r.Group("/api/v1")` 之下，自动继承 Auth +
// Readonly；破坏性路由额外挂 security.ConfirmMiddleware 实现双因子确认。
//
// R5 边界注（task-2.1 §5.3）：NewRouter 签名扩展自 task-1.3，由 task-2.1 §3
// "装配点修改"明示授权，task-1.3 §10 下游 task 影响已注明「Phase 2 task-2.1
// 在本 BFF 骨架上挂载，不重写骨架」。
func NewRouter(adapter coreadapter.CoreAdapter, secCfg *security.Config, token string) *gin.Engine {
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

	// AC3/AC5 (task-1.3)：最小只读路径——经 coreadapter 唯一边界取 Core 健康。
	api.GET("/health/core", func(c *gin.Context) {
		health, err := adapter.Health(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, health)
	})

	return r
}
