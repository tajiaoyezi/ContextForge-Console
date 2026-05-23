package observability

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
)

// SSEHandler 返回 Gin handler，长连接订阅 Hub 并按 SSE 格式推送 event 到客户端
// （AC4：单向 server push，非 WebSocket）。
//
// 客户端断开（c.Request.Context().Done）或 hub 关闭（client.Done）自动退出
// 循环并 Unsubscribe 清理。
//
// SSE 响应头：
//   - Content-Type: text/event-stream — 触发浏览器 EventSource 解析
//   - Cache-Control: no-cache — 禁止中间层缓存
//   - Connection: keep-alive — 长连接
//   - X-Accel-Buffering: no — 禁 nginx/反向代理输出缓冲，事件实时推送
//
// 事件格式：单条 event 一行 `data: <json>\n\n`（SSE 协议规范）；客户端按
// EventSource onmessage 接收。Gin c.Stream 自动 flush。
func SSEHandler(h *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "text/event-stream")
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.Writer.Header().Set("Connection", "keep-alive")
		c.Writer.Header().Set("X-Accel-Buffering", "no")

		client := h.Subscribe()
		defer h.Unsubscribe(client)

		clientCtx := c.Request.Context()

		c.Stream(func(w io.Writer) bool {
			select {
			case evt, ok := <-client.Send:
				if !ok {
					return false
				}
				payload, err := json.Marshal(evt)
				if err != nil {
					// 编码失败：跳过这条 event，保持流（避免单 event 失败拖死整流）
					return true
				}
				if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
					// 写入失败（客户端已断开 / 反向代理关连接）→ 退出
					return false
				}
				return true
			case <-client.Done:
				return false
			case <-clientCtx.Done():
				return false
			}
		})
	}
}
