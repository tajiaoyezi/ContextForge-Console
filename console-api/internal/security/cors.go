package security

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware 是 CORS 收敛 gin middleware（§5.3 / AC3）：
//   - cfg.CORSOrigins 空（默认）→ deny-all（不写 Access-Control-Allow-Origin）
//   - 请求 Origin 命中 cfg.CORSOrigins 白名单 → 回写**该 origin**（非通配 *）
//   - 不引第三方 gin-contrib/cors（spec §5.2 明禁 — 自写 30 行更可控）。
//
// 选择不放通 OPTIONS 的设计意图：secure-by-default 默认对跨源不友好，需用户
// 显式配置白名单才放通。命中白名单的 OPTIONS 返 204 + CORS 头一套。
func CORSMiddleware(cfg *Config) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(cfg.CORSOrigins))
	for _, o := range cfg.CORSOrigins {
		allowed[o] = struct{}{}
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if _, ok := allowed[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
				c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Confirm")
				c.Header("Access-Control-Allow-Credentials", "true")
				if c.Request.Method == http.MethodOptions {
					c.AbortWithStatus(http.StatusNoContent)
					return
				}
			}
			// 未命中白名单：不写 Access-Control-Allow-Origin（浏览器跨源被同源策略拒）
		}
		c.Next()
	}
}
