// Package workspace 提供 task-3.2 workspace BFF endpoint 极薄 handler
// （task-3.2 §3 + §5.3 + dispatch §5.2）。
//
// D1（ADR-001）：handler 直接代理 adapter.{List,Create,Get,UpdateConfig}Workspace，
// 不在本层重实现 Core 算法、不绕过 adapter 直连 Core 内部。
// D5（ADR-005，task-2.1）：CreateHandler 入参 root_path 先经
// security.WorkspaceAllowed(secCfg, rootPath) 校验在服务端白名单内（不在 403）；
// PATCH /workspaces/:id/config 在 router.go 由 ConfirmMiddleware 双因子保护。
//
// D5 安全语义辨明（spec line 13）：
//   - 服务端 root_path 白名单（task-2.1 / 本 handler enforce）= 哪些 root_path
//     可被注册为 workspace；env CONSOLE_API_WORKSPACE_ALLOWLIST 配置
//   - workspace 内文件 allow/deny glob（本 task 数据流）= 决定 IndexJob 索引
//     哪些文件；落 Workspace.config_snapshot
// 两概念正交，不复用字段，不共享 enforce 点。
package workspace

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// updateConfigRequest PATCH /workspaces/:id/config 入参 JSON 形态。
// allowlist/denylist 是 workspace 内文件索引规则 glob（D5 语义辨明 — 与
// task-2.1 服务端 root_path 白名单是两个独立概念）。
type updateConfigRequest struct {
	Allowlist []string `json:"allowlist"`
	Denylist  []string `json:"denylist"`
}

// ListHandler — GET /api/v1/workspaces。直接代理 adapter.ListWorkspaces。
func ListHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		wss, err := adapter.ListWorkspaces(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, wss)
	}
}

// CreateHandler — POST /api/v1/workspaces。
//   - 先调 security.WorkspaceAllowed(secCfg, req.RootPath) 校验服务端白名单
//     （task-2.1 D5 — 不在白名单返 403，不调 adapter）
//   - 通过 → adapter.CreateWorkspace 落 Core
func CreateHandler(adapter coreadapter.CoreAdapter, secCfg *security.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req contractv1.WorkspaceCreate
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// D5 task-2.1 服务端 root_path 白名单 enforce（与 workspace 内文件 glob 正交两概念）
		if !security.WorkspaceAllowed(secCfg, req.RootPath) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "root_path not in CONSOLE_API_WORKSPACE_ALLOWLIST",
			})
			return
		}
		ws, err := adapter.CreateWorkspace(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, ws)
	}
}

// GetHandler — GET /api/v1/workspaces/:id。直接代理 adapter.GetWorkspace。
func GetHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		ws, err := adapter.GetWorkspace(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, ws)
	}
}

// UpdateConfigHandler — PATCH /api/v1/workspaces/:id/config（router.go 已挂
// ConfirmMiddleware 双因子；handler 内只校验 body + 调 adapter）。改文件索引
// 规则视为破坏性（影响后续 IndexJob 索引范围）。
func UpdateConfigHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req updateConfigRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ws, err := adapter.UpdateConfigWorkspace(c.Request.Context(), id, req.Allowlist, req.Denylist)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, ws)
	}
}
