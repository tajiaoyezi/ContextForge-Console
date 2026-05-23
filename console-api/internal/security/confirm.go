package security

import "github.com/gin-gonic/gin"

// ConfirmMiddleware 是破坏性操作二次确认 gin middleware（§5.3 / AC5）：
//   - 要求 X-Confirm: yes header **和** ?confirm=true query 同时存在（双因子）
//   - 缺一返 412 Precondition Failed {"error":"confirmation required"}
//
// RED skeleton: 待 GREEN 阶段实现双因子判定 + 412 响应。
func ConfirmMiddleware(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		panic("security.ConfirmMiddleware: not implemented (RED skeleton — see GREEN commit)")
	}
}
