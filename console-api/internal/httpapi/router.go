// Package httpapi 是 console-api 的 BFF HTTP 编排层（task-1.3 §5.3）。
//
// D1（ADR-001）：BFF 仅编排不重处理 —— 所有 Core 访问只经
// coreadapter.CoreAdapter 唯一边界（依赖注入 NewRouter，便于单测注入替身），
// 不在本层重实现 Core 算法、不绕过 adapter 直连 Core 内部。
// D4（ADR-004）：对前端用 REST + OpenAPI 契约（OpenAPI 文档经端点暴露）。
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
)

// NewRouter 装配 console-api BFF 的 gin engine（task-1.3 §5.3）：
// 依赖注入 coreadapter.CoreAdapter（Phase 1 注入 MockAdapter），注册
// GET /healthz、GET /openapi.json、GET /api/v1/health/core。
//
// RED 骨架（implement.md 步 2a）：签名/可编译就位，体内刻意显式 panic，
// 使 TEST-1.3.1~5 因功能未实现而失败（断言失败型真红，非编译错）。
func NewRouter(adapter coreadapter.CoreAdapter) *gin.Engine {
	panic("unimplemented: task-1.3 console-api NewRouter (RED skeleton)")
}
