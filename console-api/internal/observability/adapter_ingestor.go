// Package observability task-7.2 §5.3 AdapterIngestor — 后台 goroutine 经
// adapter.StreamObservability 拉 Core 侧事件 → hub.Publish 注入 Hub。
//
// Core 不可达时指数退避重连（5s → 10s → ... → 5m 上限）+ publish
// ingestor_disconnected 事件让前端 / aggregator 见 Core 离线状态。
package observability

import (
	"context"
	"log"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// AdapterIngestor 拉 Core observability stream 注入 Hub。
type AdapterIngestor struct {
	adapter coreadapter.CoreAdapter
	hub     *Hub
	// 退避起步 / 上限（v1.0 hardcoded；env CONSOLE_API_OBS_INGESTOR_* 留 v1.x 扩）
	backoffStart time.Duration
	backoffMax   time.Duration
}

// NewAdapterIngestor 建 ingestor。
func NewAdapterIngestor(adapter coreadapter.CoreAdapter, hub *Hub) *AdapterIngestor {
	return &AdapterIngestor{
		adapter:      adapter,
		hub:          hub,
		backoffStart: 5 * time.Second,
		backoffMax:   5 * time.Minute,
	}
}

// Run 启动主循环（阻塞，由 main.go 在 goroutine 起）。
//   - 调 adapter.StreamObservability(ctx) 拿 chan
//   - chan 关闭 / err → 指数退避 + publish ingestor_disconnected event
//   - 收 event → hub.Publish(event)
//   - ctx Done → 退出
func (i *AdapterIngestor) Run(ctx context.Context) {
	backoff := i.backoffStart
	for {
		if ctx.Err() != nil {
			return
		}
		ch, err := i.adapter.StreamObservability(ctx)
		if err != nil {
			i.publishDisconnected(err.Error())
			log.Printf("observability ingestor: StreamObservability err=%v; sleeping %s", err, backoff)
			if !i.sleep(ctx, backoff) {
				return
			}
			backoff = nextBackoff(backoff, i.backoffMax)
			continue
		}
		// 收到 channel → 重置 backoff
		backoff = i.backoffStart
		i.consume(ctx, ch)
		// channel 关闭 → 重连
		i.publishDisconnected("stream closed")
		if !i.sleep(ctx, backoff) {
			return
		}
		backoff = nextBackoff(backoff, i.backoffMax)
	}
}

// consume 从 chan 拉 event 注入 Hub，直到 chan 关闭或 ctx Done。
func (i *AdapterIngestor) consume(ctx context.Context, ch <-chan contractv1.ObservabilityEvent) {
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			i.hub.Publish(ev)
		}
	}
}

// publishDisconnected 推一条 ingestor_disconnected event 到 Hub
// （前端 + aggregator 见 Core offline 状态；同 task-2.2 health probe offline 态对齐）。
func (i *AdapterIngestor) publishDisconnected(reason string) {
	if i.hub == nil {
		return
	}
	i.hub.Publish(contractv1.ObservabilityEvent{
		EventID:   "evt-ingestor-disconnected-" + reason,
		EventType: "ingestor_disconnected",
		Severity:  "warning",
		Source:    "agent", // 归到 agent 链路（observability agent 侧故障）
		Message:   "adapter.StreamObservability lost: " + reason,
		Timestamp: time.Now(),
		Availability: contractv1.FieldAvailability{
			Object: "ObservabilityEvent",
		},
	})
}

// sleep ctx-aware；ctx Done 时返 false（caller 退出 loop）。
func (i *AdapterIngestor) sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

// nextBackoff 指数 ×2 + 上限 clamp。
func nextBackoff(cur, max time.Duration) time.Duration {
	next := cur * 2
	if next > max {
		next = max
	}
	return next
}
