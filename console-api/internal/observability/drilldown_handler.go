// Package observability task-7.2 §5.3 BFF endpoints — aggregated / events / drilldown。
package observability

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// RegisterAggregatedRoutes 注册聚合相关路由（router.go 在 /api/v1 group 调用）。
//   - GET  /api/v1/observability/aggregated   返 AggregatedView snapshot
//   - GET  /api/v1/observability/events       query: source / severity / event_type / since / limit
//     event_type 支持 "foo.bar" 严格等或 "foo.*" 前缀 (PR-D ADR-021 memory.* 桥接消费)
//   - POST /api/v1/observability/drilldown    body: DrilldownRequest
//
// 中间件链：/api/v1 group 已挂 AuthMiddleware + ReadonlyMiddleware；drilldown
// 是聚合 read（非破坏性）— 不挂 ConfirmMiddleware。
func RegisterAggregatedRoutes(rg *gin.RouterGroup, adapter coreadapter.CoreAdapter, secCfg *security.Config, agg *Aggregator) {
	rg.GET("/observability/aggregated", aggregatedHandler(agg))
	rg.GET("/observability/events", eventsHandler(agg))
	rg.POST("/observability/drilldown", drilldownHandler(adapter, secCfg))
}

func aggregatedHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, agg.Snapshot())
	}
}

func eventsHandler(agg *Aggregator) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := EventsFilter{
			Source:    c.Query("source"),
			Severity:  c.Query("severity"),
			EventType: c.Query("event_type"),
		}
		if v := c.Query("since"); v != "" {
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				filter.Since = t
			}
		}
		if v := c.Query("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				filter.Limit = n
			}
		}
		c.JSON(http.StatusOK, agg.ListEvents(filter))
	}
}

func drilldownHandler(adapter coreadapter.CoreAdapter, secCfg *security.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req DrilldownRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.TraceID == "" && req.JobID == "" && req.QueryID == "" && req.CitationID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "至少需要一个关联键 (trace_id / job_id / query_id / citation_id)"})
			return
		}
		result, err := Drilldown(c.Request.Context(), adapter, secCfg, req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}
