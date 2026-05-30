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
	"fmt"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// mockProgressStages 是模拟的四阶段 + 累进 percent（对齐 PRD Phase 3「parse/chunk/embed/index」）。
var mockProgressStages = []struct {
	name    string
	percent int
}{
	{"parse", 25},
	{"chunk", 50},
	{"embed", 75},
	{"index", 100},
}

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
//
// 每阶段前等 every，其间 select ctx.Done() 响应取消 —— ctx 是应用级 ctx（R-reqctx），
// 取消即退出（AC3）；走完 index/100 自终止（bounded，多次 TriggerIndex 各自有界，不泄漏）。
func (m *MockAdapter) simulateIndexProgress(ctx context.Context, pub EventPublisher, every time.Duration, jobID string) {
	if ctx == nil {
		ctx = context.Background() // 防御：SetProgressPublisher 期望非 nil ctx；兜底避免 ctx.Done() panic
	}
	if every <= 0 {
		every = 2 * time.Second // 默认：四阶段 ~6s 铺满，稳落 phase-3 §6 smoke 的 25s SSE 窗口
	}
	for _, st := range mockProgressStages {
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
		pub.Publish(newMockProgressEvent(jobID, st.name, st.percent))
	}
}

// newMockProgressEvent 内联构造 job_progress 事件，shape 对齐 jobs.buildEvent（因 import
// cycle 不能直接调 jobs.PublishProgress，见本文件顶部 R-cycle 注）。grep 只看 event_type，
// Source="coreadapter.mock" 标明 mock 来源、不扰 5 链路 source 路由。
func newMockProgressEvent(jobID, stage string, percent int) contractv1.ObservabilityEvent {
	id := jobID // 局部拷贝防 *string 指针共享
	return contractv1.ObservabilityEvent{
		EventID:      fmt.Sprintf("evt-mock-job_progress-%s-%d", stage, time.Now().UnixNano()),
		EventType:    "job_progress",
		Severity:     "info",
		Source:       "coreadapter.mock",
		Message:      fmt.Sprintf("stage=%s percent=%d", stage, percent),
		Timestamp:    time.Now(),
		JobID:        &id,
		Availability: complete("ObservabilityEvent"),
	}
}
