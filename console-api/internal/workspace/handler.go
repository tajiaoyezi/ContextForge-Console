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
	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// ListHandler — GET /api/v1/workspaces
func ListHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// RED 占位
		c.AbortWithStatus(501)
	}
}

// CreateHandler — POST /api/v1/workspaces
//   - 先调 security.WorkspaceAllowed(secCfg, req.RootPath) 校验服务端白名单
//   - 通过 → adapter.CreateWorkspace 落 Core
//   - 不通过 → 403 + 错误说明
func CreateHandler(adapter coreadapter.CoreAdapter, secCfg *security.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// RED 占位
		c.AbortWithStatus(501)
	}
}

// GetHandler — GET /api/v1/workspaces/:id
func GetHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// RED 占位
		c.AbortWithStatus(501)
	}
}

// UpdateConfigHandler — PATCH /api/v1/workspaces/:id/config（router.go 已挂
// ConfirmMiddleware 双因子；handler 内只校验 body + 调 adapter）。
func UpdateConfigHandler(adapter coreadapter.CoreAdapter) gin.HandlerFunc {
	return func(c *gin.Context) {
		// RED 占位
		c.AbortWithStatus(501)
	}
}
