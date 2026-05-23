package security

import (
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// 不需 token 的公开端点（§5.3 / AC2 白名单兜底）。AuthMiddleware 通常仅挂在
// /api/v1/* 路由组之后，理论上不会命中这些路径；保留兜底白名单防 router 误装配。
var authWhitelist = map[string]struct{}{
	"/healthz":      {},
	"/openapi.json": {},
}

// AuthMiddleware 是 Bearer token 校验 gin middleware（§5.3 / AC2）。
// 校验顺序（与实际代码一致 — m-1 follow-up 修注释漂移）：
//  1. 白名单 /healthz /openapi.json 跳过校验
//  2. 空 expected token 守门（纵深防御 m-2）→ 401
//  3. ?token=<token> query 首次访问：命中 → set cookie + 302 去 query 重定向到去 query 的 URL
//  4. cookie console_api_token 路径（首次重定向之后）
//  5. Authorization: Bearer <token> 主路径（subtle.ConstantTimeCompare 防 timing attack）
//  6. 全部未命中 → 401 {"error":"unauthorized"}
//
// 与 AC6 衔接：token 不进 log（middleware 不打 token 字面到 log；只在 stdout
// 首启链接打一次）；401 响应体不含 server-side token 字面（响应固定 unauthorized）。
func AuthMiddleware(cfg *Config, token string) gin.HandlerFunc {
	expected := []byte(token)
	return func(c *gin.Context) {
		if _, ok := authWhitelist[c.Request.URL.Path]; ok {
			c.Next()
			return
		}

		// m-2 follow-up 纵深防御：expected token 空（理论由 EnsureToken 保证非空，但 fail-closed）
		// → 直接 401，不进任何 ConstantTimeCompare（防 ("","")==1 + 空 cfg 配置漏过）。
		if len(expected) == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		// 1. ?token=<...> query 首次访问路径：命中 → set cookie + 302 去 query 重定向
		if q := c.Query("token"); q != "" {
			if subtle.ConstantTimeCompare([]byte(q), expected) == 1 {
				// HttpOnly + SameSite=Strict：防 XSS / CSRF；本地无 HTTPS 不强 Secure flag
				c.SetSameSite(http.SameSiteStrictMode)
				c.SetCookie("console_api_token", q, 0, "/", "", false, true)
				// 重定向到去 query 的 URL（防 token 留在浏览器历史 / referer）
				redirect := stripTokenQuery(c.Request.URL)
				c.Redirect(http.StatusFound, redirect)
				c.Abort()
				return
			}
			// query token 错 → 落 401 主路径
		}

		// 2. cookie 路径
		if ck, err := c.Cookie("console_api_token"); err == nil && ck != "" {
			if subtle.ConstantTimeCompare([]byte(ck), expected) == 1 {
				c.Next()
				return
			}
		}

		// 3. Bearer header 主路径
		authz := c.GetHeader("Authorization")
		if strings.HasPrefix(authz, "Bearer ") {
			provided := strings.TrimPrefix(authz, "Bearer ")
			if subtle.ConstantTimeCompare([]byte(provided), expected) == 1 {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}
}

// stripTokenQuery 返回去掉 ?token=... 之后的 URL path+query（保留其他 query 项）。
// 用于首启 query 命中后 302 重定向，防 token 留在浏览器历史 / referer。
func stripTokenQuery(u *url.URL) string {
	q := u.Query()
	q.Del("token")
	clone := *u
	clone.RawQuery = q.Encode()
	return clone.RequestURI()
}
