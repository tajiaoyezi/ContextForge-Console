// Package platform — ContextForge v0.8 ack 新增 3 个 BFF passthrough endpoint。
//
// 设计：极薄 handler，直接 call adapter，错误经 BadGateway 透传给前端
// （ContextForge contract v1 已稳定，BFF 不再 derive 业务逻辑）。
//
// 加在 platform 包而非 observability/eval 模块原因：
//   - chunks stats / queries / detailed health 不属于任一现有 feature 模块
//   - v0.8 add-only batch 期望集中维护
package platform

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// RegisterV8Routes 注册 ContextForge v0.8 ack 3 个 endpoint。
//   - GET /api/v1/stats/chunks         (P1 #3 Dashboard "已索引块" KPI)
//   - GET /api/v1/queries              (P1 #5 Dashboard "最近搜索查询" panel)
//   - GET /api/v1/health/core/detailed (P2 #7 CoreHealthCard 5 链路细分)
func RegisterV8Routes(rg *gin.RouterGroup, adapter coreadapter.CoreAdapter) {
	rg.GET("/stats/chunks", chunkStatsHandler(adapter))
	rg.GET("/queries", recentQueriesHandler(adapter))
	rg.GET("/health/core/detailed", detailedHealthHandler(adapter))
}

// chunkStatsHandler GET /v1/stats/chunks → adapter.GetChunkStats
func chunkStatsHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		s, err := adapter.GetChunkStats(c.Request.Context(), c.Query("workspace_id"))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, s)
	}
}

// recentQueriesHandler GET /v1/queries → adapter.ListQueries
func recentQueriesHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := 0
		if v := c.Query("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				limit = n
			}
		}
		rows, err := adapter.ListQueries(c.Request.Context(), limit)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		// 确保 nil → [] 让前端 Zod schema 不 fail
		if rows == nil {
			rows = []contractv1.QueryRecord{}
		}
		c.JSON(http.StatusOK, rows)
	}
}

// detailedHealthHandler GET /v1/health/core/detailed → adapter.GetDetailedHealth
// 与现有 /v1/health/core (probe-based binary view) 并存；本 endpoint opt-in 直调 adapter
// （不走 probe cache，保证 5 链路实时拿；UI poll ≥ 30s by ADR-020）。
func detailedHealthHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		h, err := adapter.GetDetailedHealth(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, h)
	}
}
