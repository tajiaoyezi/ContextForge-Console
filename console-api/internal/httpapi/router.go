// Package httpapi 是 console-api 的 BFF HTTP 编排层（task-1.3 §5.3）。
//
// D1（ADR-001）：BFF 仅编排不重处理 —— 所有 Core 访问只经
// coreadapter.CoreAdapter 唯一边界（依赖注入 NewRouter，便于单测注入替身），
// 不在本层重实现 Core 算法、不绕过 adapter 直连 Core 内部。
// D4（ADR-004）：对前端用 REST + OpenAPI 契约（OpenAPI 文档经端点暴露）。
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
)

// NewRouter 装配 console-api BFF 的 gin engine（task-1.3 §5.3）：依赖注入
// coreadapter.CoreAdapter（Phase 1 注入 MockAdapter），注册 GET /healthz、
// GET /openapi.json、GET /api/v1/health/core。BFF 仅编排：Core 访问经
// adapter 唯一边界，不重处理（AC5 / D1）。
func NewRouter(adapter coreadapter.CoreAdapter) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// AC1：存活/就绪探针，返回 console-api 健康状态。
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "console-api"})
	})

	// AC2：OpenAPI 3.0 契约文档（D4 REST+OpenAPI）。
	r.GET("/openapi.json", func(c *gin.Context) {
		spec, err := openAPIJSON()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "openapi generation failed"})
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", spec)
	})

	// AC3/AC5：最小只读路径——经 coreadapter 唯一边界取 Core 健康，证明
	// console-web → console-api → coreadapter → (Mock) Core 空链路连通。
	// BFF 仅转发编排，不在本层重实现 Core 逻辑、不绕过 adapter（D1）。
	r.GET("/api/v1/health/core", func(c *gin.Context) {
		health, err := adapter.Health(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, health)
	})

	return r
}
