// task-5.1 §5.3 — Gin handler 注册 + 6 个 handler 函数。
//
// 路由表（详见 RegisterRoutes doc）：
//   - GET    /api/v1/memory                  list (query: agent_id 必填 / scope / namespace / include_deleted)
//   - GET    /api/v1/memory/:id              get
//   - POST   /api/v1/memory/:id/pin          pin            （非破坏性，不挂 ConfirmMiddleware）
//   - POST   /api/v1/memory/:id/deprecate    deprecate      （破坏性，+ ConfirmMiddleware）
//   - POST   /api/v1/memory/:id/soft-delete  softDelete     （破坏性，+ ConfirmMiddleware）
//   - GET    /api/v1/memory-ops/history      historyHandler
//
// Actor v1.0 = "console-local"（单用户 + localhost bind；v1.x 多用户场景从
// Auth 中间件解析的 user/agent ID 注入）。
package memory

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// defaultActor v1.0 单用户 + localhost bind 场景下的固定 actor 标记（v1.x
// 多用户场景改为从 Auth middleware 提取的 user/agent ID）。
const defaultActor = "console-local"

// RegisterRoutes 路由注册（router.go 在 /api/v1 group 调用）。
//
// 进 group 时已挂 AuthMiddleware + ReadonlyMiddleware（task-2.1）；本函数额外在
// deprecate / soft-delete 路由分组挂 ConfirmMiddleware（双因子 X-Confirm:yes
// header + ?confirm=true query；412 if 任一缺）。pin / list / get / history
// **不**挂 ConfirmMiddleware（pin 非破坏性；后三个只读）。
//
// AC6 / D5 preview 收敛：list / get handler 在返响应前调
// security.MaybeRedactPreview(secCfg, body) 经 PreviewEnabled=false 默认清空
// content_preview 字段（fail-closed — 未识别类型/nil cfg 返 error 拒返数据）。
//
// Error → HTTP code 映射：
//   - 参数错（agent_id 缺）→ 400
//   - adapter Core 不可达 / 操作失败 → 502 Bad Gateway
//   - store 内部错 → 500
//   - preview 清空失败 fail-closed → 500
func RegisterRoutes(rg *gin.RouterGroup, svc *Service, secCfg *security.Config) {
	rg.GET("/memory", listHandler(svc, secCfg))
	rg.GET("/memory/:id", getHandler(svc, secCfg))
	rg.POST("/memory/:id/pin", pinHandler(svc))
	rg.GET("/memory-ops/history", historyHandler(svc))

	// 破坏性操作子 group 挂 ConfirmMiddleware（双因子 412）。
	confirmGroup := rg.Group("")
	confirmGroup.Use(security.ConfirmMiddleware(secCfg))
	confirmGroup.POST("/memory/:id/deprecate", deprecateHandler(svc))
	confirmGroup.POST("/memory/:id/soft-delete", softDeleteHandler(svc))
}

func listHandler(svc *Service, secCfg *security.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope, err := ParseScope(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		includeDeleted := c.Query("include_deleted") == "true"
		items, err := svc.ListMemoryByScope(c.Request.Context(), scope, includeDeleted)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		// AC6 D5 preview 收敛：MaybeRedactPreview off → 清空 ContentPreview；
		// fail-closed 内部错返 500 拒返数据（不降级返原文）。
		redacted, err := security.MaybeRedactPreview(secCfg, items)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "preview redaction failed: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, redacted)
	}
}

func getHandler(svc *Service, secCfg *security.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		mem, err := svc.GetMemory(c.Request.Context(), id)
		if err != nil {
			// reviewer PR #47 m-1 fix — not-found 应映射 404 而非 502；
			// contractv1 暂未定 ErrMemoryNotFound 常量，用字符串匹配 fallback
			// （Mock adapter 错误格式 "memory %s not found"；未来 PG adapter
			// 落地时改为 errors.Is(err, contractv1.ErrMemoryNotFound)）。
			if strings.Contains(err.Error(), "not found") {
				c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		// AC6 D5 preview 收敛：单对象 MemoryItem 路径同款。
		redacted, err := security.MaybeRedactPreview(secCfg, mem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "preview redaction failed: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, redacted)
	}
}

func pinHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := svc.PinMemory(c.Request.Context(), id, defaultActor); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "pinned", "memory_id": id})
	}
}

func deprecateHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := svc.DeprecateMemory(c.Request.Context(), id, defaultActor); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "deprecated", "memory_id": id})
	}
}

func softDeleteHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := svc.SoftDeleteMemory(c.Request.Context(), id, defaultActor); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "soft_deleted", "memory_id": id})
	}
}

// historyHandler GET /memory-ops/history（query: memory_id / op_type / since /
// until / limit）。返 []contractv1.MemoryOperation（store.MemoryOpRecord 转 API
// 层表达）。
func historyHandler(svc *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		filter := HistoryFilter{
			MemoryID: c.Query("memory_id"),
			OpType:   OpType(c.Query("op_type")),
		}
		// reviewer PR #47 n-6 fix — query parse 失败应返 400 而非静默 swallow 用零值
		if v := c.Query("since"); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query: since must be RFC3339 (e.g. 2026-05-23T00:00:00Z): " + err.Error()})
				return
			}
			filter.Since = &t
		}
		if v := c.Query("until"); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query: until must be RFC3339 (e.g. 2026-05-23T00:00:00Z): " + err.Error()})
				return
			}
			filter.Until = &t
		}
		if v := c.Query("limit"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query: limit must be integer: " + err.Error()})
				return
			}
			filter.Limit = n
		}
		records, err := svc.ListOperationHistory(c.Request.Context(), filter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		out := make([]contractv1.MemoryOperation, len(records))
		for i, r := range records {
			out[i] = toMemoryOperation(r)
		}
		c.JSON(http.StatusOK, out)
	}
}

// toMemoryOperation 把 store.MemoryOpRecord 转 contractv1.MemoryOperation
// （API 层暴露 — must-have 8 字段全 + FieldAvailability）。
func toMemoryOperation(r store.MemoryOpRecord) contractv1.MemoryOperation {
	return contractv1.MemoryOperation{
		ID:            r.ID,
		MemoryID:      r.MemoryID,
		OpType:        r.OpType,
		Actor:         r.Actor,
		CreatedAt:     r.CreatedAt,
		SchemaVersion: r.SchemaVersion,
		Metadata:      r.Metadata,
		Availability: contractv1.FieldAvailability{
			Object: "MemoryOperation",
		},
	}
}
