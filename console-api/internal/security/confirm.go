package security

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ConfirmMiddleware 是破坏性操作二次确认 gin middleware（§5.3 / AC5）：
//   - 要求 X-Confirm: yes header **和** ?confirm=true query **同时存在**（双因子）
//   - 缺一返 412 Precondition Failed {"error":"confirmation required"}
//
// 仅挂在指定的破坏性路由（删 memory / 取消 job / 改 workspace 配置等，
// 由 caller 在路由分组挂；本 task 不实装具体业务路由 — 由 task-3.x / 5.x 挂载）。
//
// 双因子选择 header + query 而非 short TTL token：v1.0 单用户 + localhost bind
// 无 CSRF 威胁面（已被 D5 主收敛阻断），双因子防的是误操作。Spec §3 Out-of-Scope
// 明确将"短 TTL confirm token 状态机"推到 v1.x 多用户场景。
func ConfirmMiddleware(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		headerOK := c.GetHeader("X-Confirm") == "yes"
		queryOK := c.Query("confirm") == "true"
		if !(headerOK && queryOK) {
			c.AbortWithStatusJSON(http.StatusPreconditionFailed, gin.H{"error": "confirmation required"})
			return
		}
		c.Next()
	}
}
