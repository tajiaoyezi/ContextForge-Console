package jobs

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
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
//
// Error → HTTP code mapping：
//   - store.ErrJobNotFound → 404
//   - CanTransition 拒（状态机错） → 409 Conflict
//   - adapter Core 不可达 → 502 Bad Gateway（不挂起请求）
//   - 其他 → 500 + JSON error body
func RegisterRoutes(rg *gin.RouterGroup, svc *Service, secCfg *security.Config) {
	rg.POST("/jobs", createHandler(svc))
	rg.POST("/jobs/:id/retry", retryHandler(svc))
	rg.GET("/jobs", listHandler(svc))
	rg.GET("/jobs/:id", getHandler(svc))

	// cancel 子 group 挂 ConfirmMiddleware（双因子 412 防误操作）
	cancelGroup := rg.Group("")
	cancelGroup.Use(security.ConfirmMiddleware(secCfg))
	cancelGroup.POST("/jobs/:id/cancel", cancelHandler(svc))
}

func createHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createIndexJobRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.WorkspaceID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id required"})
			return
		}
		job, err := svc.CreateIndexJob(c.Request.Context(), req.WorkspaceID, "console")
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, job)
	}
}

func cancelHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := svc.CancelIndexJob(c.Request.Context(), id); err != nil {
			if errors.Is(err, store.ErrJobNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
				return
			}
			// CanTransition 拒 / adapter Core 不可达 → 409（合并到 conflict，UI 据 error 信息辨）
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "cancelled", "job_id": id})
	}
}

func retryHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		job, err := svc.RetryIndexJob(c.Request.Context(), id)
		if err != nil {
			if errors.Is(err, store.ErrJobNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
				return
			}
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, job)
	}
}

func listHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := ListFilter{
			WorkspaceID: c.Query("workspace_id"),
			Status:      c.Query("status"),
		}
		if p, err := strconv.Atoi(c.Query("page")); err == nil {
			filter.Page = p
		}
		if s, err := strconv.Atoi(c.Query("size")); err == nil {
			filter.Size = s
		}
		list, err := svc.ListIndexJobs(c.Request.Context(), filter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, list)
	}
}

func getHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		job, err := svc.GetIndexJob(c.Request.Context(), id)
		if err != nil {
			if errors.Is(err, store.ErrJobNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, job)
	}
}
