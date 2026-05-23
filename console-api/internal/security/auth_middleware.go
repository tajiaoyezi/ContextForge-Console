package security

import "github.com/gin-gonic/gin"

// AuthMiddleware 是 Bearer token 校验 gin middleware（§5.3 / AC2）：
//   - 白名单（/healthz, /openapi.json）跳过校验
//   - Authorization: Bearer <token> 主路径；subtle.ConstantTimeCompare 防 timing attack
//   - ?token=<token> query 命中后 set cookie + 302 重定向到去 query 的 URL
//   - 失败返 401 {"error":"unauthorized"}
//
// RED skeleton: 待 GREEN 阶段实现 Bearer / query / cookie 三条路径 + 401 +
// 白名单跳过。
func AuthMiddleware(cfg *Config, token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		panic("security.AuthMiddleware: not implemented (RED skeleton — see GREEN commit)")
	}
}
