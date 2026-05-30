package coreadapter

// task-3.3 (issue #43) —— Mock CoreAdapter 的 index job 阶段进度模拟。
//
// 背景：phase-3 §6 AC-P3-5 期望 SSE 收到 event_type=job_progress 阶段事件；v1.0 Mock
// 只返 canned queued IndexJob、不模拟 stage progress → smoke partial。本文件让 Mock 在
// TriggerIndex 后经注入的 EventPublisher 模拟 parse→chunk→embed→index 四阶段进度。
//
// 两处关键约束（见 task-3.3 spec §8）：
//   - R-cycle：coreadapter 不能 import observability(*Hub)/jobs(PublishProgress)（二者反向
//     import coreadapter → import cycle）。故在本包定义只依赖 contractv1 的窄接口
//     EventPublisher，装配点（main.go）注入 *observability.Hub（结构上满足该接口）。
//   - R-reqctx：进度 goroutine 绑**应用级 ctx**（SetProgressPublisher 注入），非 TriggerIndex
//     的 per-request ctx —— 否则 HTTP 响应一返回 request ctx 即取消，goroutine 当场死。

import (
	"context"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// EventPublisher 是 coreadapter 发布 ObservabilityEvent 的窄接口（DIP；仅依赖 contractv1）。
// *observability.Hub 的 Publish(contractv1.ObservabilityEvent) 结构上满足之。
type EventPublisher interface {
	Publish(evt contractv1.ObservabilityEvent)
}

// SetProgressPublisher 注入进度事件发布器 + 应用级 ctx + 阶段间隔。
// 不调用 / 传 nil publisher → TriggerIndex 行为与现状一致（不 emit、不 spawn）。
// 装配点在 hub/ctx 建好后调用（避免改 NewCoreAdapter 签名 / 不下移构造）。
func (m *MockAdapter) SetProgressPublisher(pub EventPublisher, appCtx context.Context, every time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.progressPub = pub
	m.progressCtx = appCtx
	m.progressInterval = every
}

// simulateIndexProgress 后台模拟四阶段 job_progress（TriggerIndex 在 pub != nil 时 go 起）。
// 入参由 TriggerIndex 在持锁时捕获后传入（避免 goroutine 读共享字段，race-clean）。
func (m *MockAdapter) simulateIndexProgress(ctx context.Context, pub EventPublisher, every time.Duration, jobID string) {
	// RED 骨架：emission 逻辑未实现（GREEN 阶段填）。
}
