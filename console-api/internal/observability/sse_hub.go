// Package observability 提供 SSE 推送基础设施 + Core 健康检查（task-2.2 §5.3）。
//
// D4（ADR-004）：v1.0 实时通道为 SSE（单向服务端推送）；非 WebSocket。
// D1（ADR-001）：健康检查经 coreadapter 唯一边界探测 Core，不直连 Core 内部。
// 单进程内 broadcast 不引 pub/sub 库（nats / redis pubsub / r3labs-sse 等均禁；
// spec §5.2），sync.RWMutex + chan 已够。
package observability

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// defaultClientChanBuffer 是 Client.Send chan 缓冲容量。容量满即 drop（防 slow
// consumer 拖死 hub，spec §3 模块表"SSE Hub"）。
const defaultClientChanBuffer = 32

// defaultTickerInterval 是生产默认 mock-heartbeat 间隔（10s，spec §3）。
const defaultTickerInterval = 10 * time.Second

// Hub 是 SSE broadcaster：管理订阅者集 + Publish 广播 + 内部 mock-heartbeat
// ticker goroutine（AC1 兜底事件源）。
//
// 锁规则：hub.mu 守护 clients map 的读写以及 Client.Done 的 close。Publish
// 用 RLock（broadcast 是读 map）；Subscribe / Unsubscribe / ctx.Done 清理用
// Lock。Client.Done 一律在 hub.mu 守护下 close + delete map，保证不 double
// close（Unsubscribe 与 ctx.Done 路径若已 delete 则跳过 close）。
type Hub struct {
	mu             sync.RWMutex
	clients        map[*Client]struct{}
	tickerInterval time.Duration
}

// HubOption 是 NewHub 可选配置项（Test API：单测注入短 ticker 避 flaky；
// 生产 main.go 不传任何 opt，默认 10s）。
type HubOption func(*Hub)

// WithTickerInterval 覆盖默认 mock-heartbeat 间隔。
func WithTickerInterval(d time.Duration) HubOption {
	return func(h *Hub) {
		h.tickerInterval = d
	}
}

// Client 是单个 SSE 订阅者（一个连接一个 Client）。
type Client struct {
	// Send 是事件投递 chan；Publish 写入；SSEHandler goroutine 读出按 SSE 格式
	// 编码写客户端。chan 满即被 Publish drop（防 slow client 拖死 hub）。
	Send chan contractv1.ObservabilityEvent
	// Done 在客户端被强制清理（ctx.Done / Unsubscribe）时关闭，SSEHandler 据此
	// 退出 Stream 循环。
	Done chan struct{}
}

// NewHub 建 hub。ctx Done 时停 ticker + 清理所有 client.Done（无 goroutine
// leak）。opts 可选（生产 main.go 不传，默认 10s ticker；单测可传
// WithTickerInterval 加速）。
func NewHub(ctx context.Context, opts ...HubOption) *Hub {
	h := &Hub{
		clients:        make(map[*Client]struct{}),
		tickerInterval: defaultTickerInterval,
	}
	for _, opt := range opts {
		opt(h)
	}
	go h.runMockHeartbeat(ctx)
	return h
}

// runMockHeartbeat 是内部 ticker goroutine：每 tickerInterval Publish 一条
// mock-heartbeat 事件（AC1 兜底事件源 — 真实 feature 事件源由各 phase task 自
// 接，本 task 不接）；ctx Done 时停 ticker + 清理所有 client.Done。
func (h *Hub) runMockHeartbeat(ctx context.Context) {
	ticker := time.NewTicker(h.tickerInterval)
	defer ticker.Stop()
	for {
		select {
		case t := <-ticker.C:
			h.Publish(contractv1.ObservabilityEvent{
				EventID:      fmt.Sprintf("evt-mock-heartbeat-%d", t.UnixNano()),
				EventType:    "mock-heartbeat",
				Severity:     "info",
				Source:       "observability",
				Message:      "mock heartbeat from observability hub",
				Timestamp:    t,
				Availability: contractv1.FieldAvailability{Object: "ObservabilityEvent"},
			})
		case <-ctx.Done():
			h.mu.Lock()
			for c := range h.clients {
				close(c.Done)
				delete(h.clients, c)
			}
			h.mu.Unlock()
			return
		}
	}
}

// Subscribe 客户端订阅；返回 Client（SSEHandler 从 Client.Send 读 event 转
// SSE data: 行）。
func (h *Hub) Subscribe() *Client {
	c := &Client{
		Send: make(chan contractv1.ObservabilityEvent, defaultClientChanBuffer),
		Done: make(chan struct{}),
	}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	return c
}

// Unsubscribe 取消订阅（客户端断开 / SSEHandler defer 调）。幂等：未注册的
// client（已被 ctx.Done 路径清理）跳过 close，避免 double close panic。
func (h *Hub) Unsubscribe(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.Done)
	}
}

// Publish 业务模块 publish event 到所有订阅者；非阻塞（chan 满即 drop +
// 日志），不返 error（best-effort 推送）。Publish 用 RLock 允许多个 Publish
// 并发，与 Subscribe/Unsubscribe（写锁）互斥。
func (h *Hub) Publish(evt contractv1.ObservabilityEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		select {
		case c.Send <- evt:
			// 投递成功
		default:
			// chan 满 → drop + 日志（防 slow client 拖死 hub）
			log.Printf("observability: dropped event %q for slow client (chan full)", evt.EventID)
		}
	}
}
