// Package observability task-7.2 §6 TEST-7.2.1 / 7.2.3 / 7.2.5 — Aggregator
// 5 链路 rolling buffer + error count + ingest 路由。
package observability_test

import (
	"context"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
)

func newTestAgg(t *testing.T) (*observability.Hub, *observability.Aggregator, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
	agg := observability.NewAggregator(hub, &observability.AggConfig{Buffer: 5, TTL: time.Hour})
	go agg.Run(ctx)
	// 让 agg goroutine 完成 Subscribe（避 race：Run 内 Hub.Subscribe 才能收 event）
	time.Sleep(20 * time.Millisecond)
	return hub, agg, cancel
}

func newEvent(source, severity, eventID string) contractv1.ObservabilityEvent {
	return contractv1.ObservabilityEvent{
		EventID:   eventID,
		EventType: "test_event",
		Severity:  severity,
		Source:    source,
		Message:   "test " + eventID,
		Timestamp: time.Now(),
	}
}

// TEST-7.2.1 / AC1: 5 链路聚合 — events 按 source 正确分桶
func TestAggregatorRoutesByChain(t *testing.T) {
	hub, agg, cancel := newTestAgg(t)
	defer cancel()
	hub.Publish(newEvent("jobs", "info", "evt-jobs-1"))
	hub.Publish(newEvent("search", "info", "evt-search-1"))
	hub.Publish(newEvent("memory", "info", "evt-memory-1"))
	hub.Publish(newEvent("eval", "info", "evt-eval-1"))
	hub.Publish(newEvent("agent", "info", "evt-agent-1"))
	// 让 ingest 完成
	time.Sleep(50 * time.Millisecond)

	snap := agg.Snapshot()
	for _, src := range observability.ChainSources {
		if cs, ok := snap.Chains[src]; !ok {
			t.Errorf("chain %q 缺失 ChainSummary", src)
		} else if cs.SampleCount != 1 {
			t.Errorf("chain %q SampleCount=%d，期望 1", src, cs.SampleCount)
		}
	}
}

// TEST-7.2.1b: rolling buffer 上限 — > Buffer 时滚出旧 events
func TestAggregatorRollingBuffer(t *testing.T) {
	hub, agg, cancel := newTestAgg(t)
	defer cancel()
	// Buffer=5，发 7 个 events → 应保最新 5
	for i := 0; i < 7; i++ {
		hub.Publish(newEvent("jobs", "info", "evt-jobs-"+itoa(i)))
	}
	time.Sleep(50 * time.Millisecond)
	snap := agg.Snapshot()
	jobs := snap.Chains["jobs"]
	if len(jobs.RecentEvents) != 5 {
		t.Errorf("RecentEvents len=%d，期望 Buffer=5", len(jobs.RecentEvents))
	}
	// 最新 5 应为 evt-jobs-2 .. evt-jobs-6
	if jobs.RecentEvents[0].EventID != "evt-jobs-2" {
		t.Errorf("rolling buffer 滚出失败：第 1 条 %q，期望 evt-jobs-2", jobs.RecentEvents[0].EventID)
	}
}

// TEST-7.2.3 / AC1: error / warning severity 计数
func TestAggregatorErrorCount(t *testing.T) {
	hub, agg, cancel := newTestAgg(t)
	defer cancel()
	hub.Publish(newEvent("search", "info", "ev-1"))
	hub.Publish(newEvent("search", "warning", "ev-2"))
	hub.Publish(newEvent("search", "error", "ev-3"))
	hub.Publish(newEvent("search", "error", "ev-4"))
	time.Sleep(50 * time.Millisecond)
	snap := agg.Snapshot()
	s := snap.Chains["search"]
	if s.ErrorCount != 3 {
		t.Errorf("ErrorCount=%d (warning+error*2)，期望 3", s.ErrorCount)
	}
}

// TEST-7.2.x ListEvents filter 行为
func TestAggregatorListEventsFilter(t *testing.T) {
	hub, agg, cancel := newTestAgg(t)
	defer cancel()
	hub.Publish(newEvent("jobs", "info", "j-1"))
	hub.Publish(newEvent("jobs", "error", "j-2"))
	hub.Publish(newEvent("search", "error", "s-1"))
	time.Sleep(50 * time.Millisecond)

	// filter source=jobs → 仅返 jobs 链路
	jobsOnly := agg.ListEvents(observability.EventsFilter{Source: "jobs"})
	if len(jobsOnly) != 2 {
		t.Errorf("filter source=jobs len=%d，期望 2", len(jobsOnly))
	}
	// filter severity=error → 仅返 error severity
	errOnly := agg.ListEvents(observability.EventsFilter{Severity: "error"})
	if len(errOnly) != 2 {
		t.Errorf("filter severity=error len=%d，期望 2", len(errOnly))
	}
}

// 未知 source → 跳过（防垃圾 source 污染统计）
func TestAggregatorIgnoresUnknownSource(t *testing.T) {
	hub, agg, cancel := newTestAgg(t)
	defer cancel()
	hub.Publish(newEvent("unknown-link", "info", "junk-1"))
	time.Sleep(50 * time.Millisecond)
	snap := agg.Snapshot()
	for src, cs := range snap.Chains {
		if cs.SampleCount != 0 {
			t.Errorf("chain %q SampleCount=%d，期望 0（未知 source 应被丢弃）", src, cs.SampleCount)
		}
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(buf[pos:])
}
