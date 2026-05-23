package jobs

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// createIndexJobRequest POST /api/v1/jobs 入参 JSON 形态。
type createIndexJobRequest struct {
	WorkspaceID string `json:"workspace_id"`
}

// RegisterRoutes 路由注册（spec §5.3 + §3 模块 handler）：
//   - rg 期望已挂 AuthMiddleware + ReadonlyMiddleware（task-2.1，由 NewRouter 提供）
//   - 本函数额外在 cancel 路由挂 ConfirmMiddleware（双因子 X-Confirm: yes header
//     + ?confirm=true query；412 Precondition Failed if 任一缺）
//
// 路由表：
//   - POST /api/v1/jobs           CreateIndexJob handler（trigger_source 注入 "console"）
//   - POST /api/v1/jobs/:id/cancel CancelIndexJob handler (+ ConfirmMiddleware)
//   - POST /api/v1/jobs/:id/retry RetryIndexJob handler
//   - GET  /api/v1/jobs           ListIndexJobs handler（query: workspace_id / status / page / size）
//   - GET  /api/v1/jobs/:id       GetIndexJob handler
func RegisterRoutes(rg *gin.RouterGroup, svc *Service, secCfg *security.Config) {
	// RED 占位：路由注册存在让 router_test 路由数断言通过，handler 内部是空 func
	// → service 调用不发生 → AC1/2/3/4 handler 测试 fail
	rg.POST("/jobs", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotImplemented)
	})
	rg.POST("/jobs/:id/retry", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotImplemented)
	})
	rg.GET("/jobs", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotImplemented)
	})
	rg.GET("/jobs/:id", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotImplemented)
	})

	// cancel 子 group 挂 ConfirmMiddleware（双因子 412 防误操作）
	cancelGroup := rg.Group("")
	cancelGroup.Use(security.ConfirmMiddleware(secCfg))
	cancelGroup.POST("/jobs/:id/cancel", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotImplemented)
	})

	_ = svc
}
