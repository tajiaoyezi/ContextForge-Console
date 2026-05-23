// Package memory 提供 task-5.1 memory 治理闭环的 service/handler/store wiring。
//
// D1（ADR-001）：所有 Core 操作经 coreadapter.CoreAdapter v3 4 新方法
// （GetMemory/PinMemory/DeprecateMemory/SoftDeleteMemory）+ 既有 ListMemory；
// 本包不重 author memory（违 D1，author 属 Core 职责），只**治理**。
//
// D5（ADR-005）：deprecate/soft-delete 破坏性必挂 ConfirmMiddleware（双因子
// X-Confirm + ?confirm=true）；pin 非破坏性不挂；hard delete v1.0 不实现
// （spec §3 Out-of-Scope）。
//
// D3（ADR-003）：每次 mutation 落 MemoryOpRecord 时显式 SchemaVersion="v1"，
// 为未来 schema 演进留埋点（同 jobs 表 schema_version 列约定）。
package memory

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// ParseScope 从 Gin query 解析 AgentScope。
//   - agent_id 必填，空 → 返 error（handler 据此返 400）
//   - scope 默认 "session"（v1.0 业务默认；UI 默认值）
//   - namespace 可选（v1.0 通常为空）
func ParseScope(c *gin.Context) (contractv1.AgentScope, error) {
	agentID := c.Query("agent_id")
	if agentID == "" {
		return contractv1.AgentScope{}, errors.New("agent_id required")
	}
	scope := c.Query("scope")
	if scope == "" {
		scope = "session"
	}
	return contractv1.AgentScope{
		AgentID:   agentID,
		Scope:     scope,
		Namespace: c.Query("namespace"),
	}, nil
}
