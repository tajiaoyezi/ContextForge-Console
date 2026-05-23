package security

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 写操作 HTTP method 集合（§5.3 / AC3 readonly 拦截范围）。
var writeMethods = map[string]struct{}{
	http.MethodPost:   {},
	http.MethodPut:    {},
	http.MethodPatch:  {},
	http.MethodDelete: {},
}

// ReadonlyMiddleware 在 cfg.Readonly=true 时拦写操作 → 403（§5.3 / AC3）：
//   - readonly 关：直接放行
//   - readonly 开 + GET/HEAD/OPTIONS：放行
//   - readonly 开 + POST/PUT/PATCH/DELETE：403 {"error":"readonly mode"}
func ReadonlyMiddleware(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !cfg.Readonly {
			c.Next()
			return
		}
		if _, blocked := writeMethods[c.Request.Method]; blocked {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "readonly mode"})
			return
		}
		c.Next()
	}
}
