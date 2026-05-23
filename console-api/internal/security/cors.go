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
	// n-2 follow-up: Readonly=true 时 preflight Allow-Methods 只 advertise 安全方法，
	// 与 ReadonlyMiddleware 在 server 端拦截写方法一致 — 让前端早期看到方法被禁。
	allowMethods := "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	if cfg.Readonly {
		allowMethods = "GET, HEAD, OPTIONS"
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if _, ok := allowed[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
				c.Header("Access-Control-Allow-Methods", allowMethods)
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
