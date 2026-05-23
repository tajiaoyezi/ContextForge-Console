package security

import "github.com/gin-gonic/gin"

// ReadonlyMiddleware 在 cfg.Readonly=true 时拦写操作 → 403（§5.3 / AC3）：
//   - readonly 关：直接放行
//   - readonly 开 + POST/PUT/PATCH/DELETE：403 {"error":"readonly mode"}
//
// RED skeleton: 待 GREEN 阶段实现 method 集合判定 + 403 响应。
func ReadonlyMiddleware(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		panic("security.ReadonlyMiddleware: not implemented (RED skeleton — see GREEN commit)")
	}
}
