package observability

import (
	"github.com/gin-gonic/gin"
)

// SSEHandler 返回 Gin handler，长连接订阅 Hub 并按 SSE 格式推送 event 到客户端
// （AC4：单向 server push，非 WebSocket）。客户端断开（c.Request.Context().Done）
// 自动 Unsubscribe 清理。
func SSEHandler(h *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		// RED 占位：GREEN 阶段填 Content-Type/Cache-Control header + c.Stream
		// 循环 + select { case evt := <-client.Send: write "data: <json>\n\n";
		// case <-client.Done: return false; case <-c.Request.Context().Done():
		// return false }
	}
}
