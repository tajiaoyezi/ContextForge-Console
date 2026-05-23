// Package eval task-6.1 §5.3 handler — 5 endpoints。
//
// D5：ReadonlyMiddleware 拦 POST /eval-runs → 403 当 Readonly=true（trigger 是写
// 操作；compare/list/get 只读）。本 handler 不挂 ConfirmMiddleware（trigger 非
// 破坏性，PRD §Decisions Log）。
package eval

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// RegisterRoutes 注册 eval 路由（router.go 在 /api/v1 group 调用）。
//   - POST /api/v1/eval-runs            triggerHandler    body: EvalRunCreate
//   - GET  /api/v1/eval-runs            listHandler       query: n, workspace_id
//   - GET  /api/v1/eval-runs/:id        getHandler
//   - GET  /api/v1/eval-runs/compare    compareHandler    query: run_ids=a,b,c (≥2 ≤MaxRecentN)
//   - GET  /api/v1/eval-runs/:id/cases  listCasesHandler  query: only_failed=true|false
func RegisterRoutes(rg *gin.RouterGroup, svc *Service) {
	rg.POST("/eval-runs", triggerHandler(svc))
	// GET /eval-runs/compare 必须先于 /:id 注册（gin 路由匹配按注册序）
	rg.GET("/eval-runs/compare", compareHandler(svc))
	rg.GET("/eval-runs", listHandler(svc))
	rg.GET("/eval-runs/:id", getHandler(svc))
	rg.GET("/eval-runs/:id/cases", listCasesHandler(svc))
}

func triggerHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req contractv1.EvalRunCreate
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if req.WorkspaceID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "workspace_id required"})
			return
		}
		run, err := svc.TriggerEvalRun(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "trigger failed", "detail": err.Error()})
			return
		}
		c.JSON(http.StatusOK, run)
	}
}

func listHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := ListFilter{
			WorkspaceID: c.Query("workspace_id"),
		}
		if v := c.Query("n"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				filter.N = n
			}
		}
		runs, err := svc.ListRecentEvalRuns(c.Request.Context(), filter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, runs)
	}
}

func getHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		run, err := svc.GetEvalRun(c.Request.Context(), id)
		if err != nil {
			if errors.Is(err, store.ErrEvalRunNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "eval run not found"})
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, run)
	}
}

func compareHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.Query("run_ids")
		if raw == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "run_ids query param required (csv)"})
			return
		}
		ids := strings.Split(raw, ",")
		// 去重 + trim
		clean := make([]string, 0, len(ids))
		seen := map[string]bool{}
		for _, id := range ids {
			id = strings.TrimSpace(id)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			clean = append(clean, id)
		}
		if len(clean) < 2 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "至少 2 个 run_ids"})
			return
		}
		cmp, err := svc.CompareEvalRuns(c.Request.Context(), clean)
		if err != nil {
			if errors.Is(err, store.ErrEvalRunNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "one or more run_ids not found"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, cmp)
	}
}

func listCasesHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		onlyFailed := c.Query("only_failed") == "true"
		cases, err := svc.ListCaseResults(c.Request.Context(), id, onlyFailed)
		if err != nil {
			if errors.Is(err, store.ErrEvalRunNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "eval run not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, cases)
	}
}
