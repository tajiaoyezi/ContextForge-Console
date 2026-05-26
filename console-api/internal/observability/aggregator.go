// Package observability task-7.2 §5.3 Aggregator — 跨 5 链路（jobs/search/memory/
// eval/agent）rolling buffer 聚合 + 错误计数 + 平均耗时。供 BFF
// GET /observability/aggregated 拉 snapshot。
//
// D1：聚合本身只消费 Hub events，不直连 Core；Adapter Ingestor 在另文件经
// adapter.StreamObservability 拉 Core 侧事件注入 Hub，本聚合器对来源透明。
package observability

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// 5 链路 source 字段值（与各 feature publish 端 Source 字段一致）。
var ChainSources = []string{"jobs", "search", "memory", "eval", "agent"}

// AggConfig 聚合配置（env 加载）。
type AggConfig struct {
	Buffer int           // 每链路 rolling buffer 上限；默认 100
	TTL    time.Duration // 事件保留时长；默认 1h
}

// LoadAggConfig 从 env 加载 aggregator 配置（带默认值）。
func LoadAggConfig() (*AggConfig, error) {
	cfg := &AggConfig{Buffer: 100, TTL: time.Hour}
	if v := os.Getenv("CONSOLE_API_OBS_AGG_BUFFER"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Buffer = n
		}
	}
	if v := os.Getenv("CONSOLE_API_OBS_AGG_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.TTL = d
		}
	}
	return cfg, nil
}

// chainState 单链路 rolling buffer + 统计。
type chainState struct {
	events        []contractv1.ObservabilityEvent
	errorCount    int
	totalDuration time.Duration
	sampleCount   int
}

// Aggregator 跨 5 链路事件聚合器（task-7.2 §5.3）。
type Aggregator struct {
	mu     sync.RWMutex
	hub    *Hub
	cfg    *AggConfig
	chains map[string]*chainState // key: jobs/search/memory/eval/agent
}

// NewAggregator 建聚合器。订阅 hub + 启用 chains state。
func NewAggregator(hub *Hub, cfg *AggConfig) *Aggregator {
	if cfg == nil {
		cfg = &AggConfig{Buffer: 100, TTL: time.Hour}
	}
	chains := make(map[string]*chainState, len(ChainSources))
	for _, src := range ChainSources {
		chains[src] = &chainState{events: make([]contractv1.ObservabilityEvent, 0, cfg.Buffer)}
	}
	return &Aggregator{hub: hub, cfg: cfg, chains: chains}
}

// Run 启动聚合主循环（阻塞；ctx Done 时退出 + Unsubscribe）。
// 由 main.go 在 goroutine 起：`go aggregator.Run(ctx)`。
func (a *Aggregator) Run(ctx context.Context) {
	client := a.hub.Subscribe()
	defer a.hub.Unsubscribe(client)
	for {
		select {
		case <-ctx.Done():
			return
		case <-client.Done:
			return
		case ev, ok := <-client.Send:
			if !ok {
				return
			}
			a.ingest(ev)
		}
	}
}

// ingest 把 event 加到对应 chain rolling buffer + 更新统计。
func (a *Aggregator) ingest(ev contractv1.ObservabilityEvent) {
	src := ev.Source
	a.mu.Lock()
	defer a.mu.Unlock()
	c, ok := a.chains[src]
	if !ok {
		// 未知 source → 跳过（不归 5 链路；防垃圾事件污染统计）
		return
	}
	c.events = append(c.events, ev)
	if len(c.events) > a.cfg.Buffer {
		// 滚出旧事件（保最新 N）
		c.events = c.events[len(c.events)-a.cfg.Buffer:]
	}
	if ev.Severity == "error" || ev.Severity == "warning" {
		c.errorCount++
	}
	// 平均耗时统计 placeholder — 真实 duration 由 caller 在 message 中携带或后续 prereq 扩
	c.sampleCount++
}

// AggregatedView Snapshot 返结构（BFF endpoint 响应）。
type AggregatedView struct {
	Chains map[string]ChainSummary `json:"chains"`
}

// ChainSummary 单链路 summary。
type ChainSummary struct {
	RecentEvents  []contractv1.ObservabilityEvent `json:"recent_events"`
	ErrorCount    int                             `json:"error_count"`
	AverageMillis float64                         `json:"average_millis"`
	SampleCount   int                             `json:"sample_count"`
}

// Snapshot 拿当前 aggregator snapshot（深拷贝；不带 mutex 出包）。
func (a *Aggregator) Snapshot() AggregatedView {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := AggregatedView{Chains: make(map[string]ChainSummary, len(a.chains))}
	for src, c := range a.chains {
		events := make([]contractv1.ObservabilityEvent, len(c.events))
		copy(events, c.events)
		avg := 0.0
		if c.sampleCount > 0 {
			avg = float64(c.totalDuration.Milliseconds()) / float64(c.sampleCount)
		}
		out.Chains[src] = ChainSummary{
			RecentEvents:  events,
			ErrorCount:    c.errorCount,
			AverageMillis: avg,
			SampleCount:   c.sampleCount,
		}
	}
	return out
}

// EventsFilter ListEvents 过滤。
// EventType "" = 不约束；以 ".*" 结尾视作前缀匹配 (eg "memory.*" → 前缀 "memory.")；
// 否则严格相等 (PR-D v0.8 ADR-021 memory.* event 桥接消费侧约定)。
type EventsFilter struct {
	Source    string
	Severity  string
	EventType string
	Since     time.Time
	Limit     int // 默认 50 上限 500
}

// matchEventType 按 EventsFilter.EventType 语义匹配。
// pattern == "" → 总命中；pattern 以 ".*" 结尾 → 前缀匹配；否则严格相等。
func matchEventType(pattern, value string) bool {
	if pattern == "" {
		return true
	}
	if len(pattern) > 2 && pattern[len(pattern)-2:] == ".*" {
		prefix := pattern[:len(pattern)-1] // 保留尾巴 "." 作为分隔符的一部分
		return len(value) >= len(prefix) && value[:len(prefix)] == prefix
	}
	return pattern == value
}

// ListEvents 按 filter 查 rolling buffer 历史事件。
func (a *Aggregator) ListEvents(filter EventsFilter) []contractv1.ObservabilityEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	if filter.Limit > 500 {
		filter.Limit = 500
	}
	out := make([]contractv1.ObservabilityEvent, 0, filter.Limit)
	// 跨 chain merge + apply filter
	for src, c := range a.chains {
		if filter.Source != "" && filter.Source != src {
			continue
		}
		for _, ev := range c.events {
			if filter.Severity != "" && filter.Severity != ev.Severity {
				continue
			}
			if !matchEventType(filter.EventType, ev.EventType) {
				continue
			}
			if !filter.Since.IsZero() && ev.Timestamp.Before(filter.Since) {
				continue
			}
			out = append(out, ev)
			if len(out) >= filter.Limit {
				return out
			}
		}
	}
	return out
}
