package observability

import (
	"github.com/gin-gonic/gin"
)

// HealthHandler 返回 Gin handler：JSON-encode probe.Snapshot() 返客户端
// （AC2 BFF 端点）。即使 Status="offline" 也返 HTTP 200（HTTP 层成功，业务
// 状态在 body —— PRD R5 异常流"已缓存只读数据仍可浏览"语义）。
func HealthHandler(p *HealthProbe) gin.HandlerFunc {
	return func(c *gin.Context) {
		// RED 占位：GREEN 阶段填 c.JSON(http.StatusOK, p.Snapshot())
	}
}
