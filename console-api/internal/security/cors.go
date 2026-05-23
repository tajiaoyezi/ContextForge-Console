package security

import "github.com/gin-gonic/gin"

// CORSMiddleware 是 CORS 收敛 gin middleware（§5.3 / AC3）：
//   - cfg.CORSOrigins 空（默认）→ deny-all（不写 Access-Control-Allow-Origin）
//   - 请求 Origin 命中白名单 → 回写**该 origin**（非通配 *）
//
// RED skeleton: 待 GREEN 阶段实现 deny-all 默认 + Origin 匹配 + 自写 30 行
// （spec §5.2 明禁 gin-contrib/cors）。
func CORSMiddleware(cfg *Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		panic("security.CORSMiddleware: not implemented (RED skeleton — see GREEN commit)")
	}
}
