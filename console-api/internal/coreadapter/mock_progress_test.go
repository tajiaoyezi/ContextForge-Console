package coreadapter_test

// task-3.3 (issue #43) — Mock CoreAdapter 模拟 index job 阶段进度的 RED 测试。
// SCEN-3.3.1 覆盖 AC1（四阶段 job_progress）/ AC2（nil publisher 向后兼容）/
// AC3（appCtx 取消 goroutine 退出，不泄漏）。

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// jobProgressSpy 实现 coreadapter.EventPublisher，线程安全收集事件。
type jobProgressSpy struct {
	mu     sync.Mutex
	events []contractv1.ObservabilityEvent
}

func (s *jobProgressSpy) Publish(evt contractv1.ObservabilityEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, evt)
}

func (s *jobProgressSpy) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}

func (s *jobProgressSpy) snapshot() []contractv1.ObservabilityEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]contractv1.ObservabilityEvent, len(s.events))
	copy(out, s.events)
	return out
}

// waitForCount 轮询直到收到 >= n 个事件或超时。
func (s *jobProgressSpy) waitForCount(n int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if s.count() >= n {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return s.count() >= n
}

func TestMockJobProgress(t *testing.T) {
	// SCEN-3.3.1 / AC1
	t.Run("TEST-3.3.1: 注入 publisher 后 TriggerIndex 模拟 parse/chunk/embed/index 四阶段 job_progress", func(t *testing.T) {
		spy := &jobProgressSpy{}
		m := coreadapter.NewMockAdapter()
		m.SetProgressPublisher(spy, context.Background(), time.Millisecond)

		job, err := m.TriggerIndex(context.Background(), "ws-test-1")
		if err != nil {
			t.Fatalf("TriggerIndex error: %v", err)
		}

		if !spy.waitForCount(4, 2*time.Second) {
			t.Fatalf("期望 >=4 个事件，实际收到 %d", spy.count())
		}

		var progress []contractv1.ObservabilityEvent
		for _, e := range spy.snapshot() {
			if e.EventType == "job_progress" {
				progress = append(progress, e)
			}
		}
		if len(progress) < 4 {
			t.Fatalf("job_progress 事件 <4：实际 %d", len(progress))
		}

		wantStages := []string{"parse", "chunk", "embed", "index"}
		wantPct := []string{"25", "50", "75", "100"}
		for i, st := range wantStages {
			msg := progress[i].Message
			if !strings.Contains(msg, "stage="+st) {
				t.Errorf("事件[%d] Message=%q 缺 stage=%s", i, msg, st)
			}
			if !strings.Contains(msg, "percent="+wantPct[i]) {
				t.Errorf("事件[%d] Message=%q 缺 percent=%s", i, msg, wantPct[i])
			}
			if progress[i].JobID == nil || *progress[i].JobID != job.JobID {
				t.Errorf("事件[%d] JobID=%v 期望 %s", i, progress[i].JobID, job.JobID)
			}
		}
	})

	// SCEN-3.3.1 / AC2
	t.Run("TEST-3.3.2: nil publisher 时 TriggerIndex 不 emit / 不 panic / 行为不变", func(t *testing.T) {
		// 默认 NewMockAdapter（从不调 SetProgressPublisher）→ pub nil
		m := coreadapter.NewMockAdapter()
		job, err := m.TriggerIndex(context.Background(), "ws-test-2")
		if err != nil {
			t.Fatalf("TriggerIndex error: %v", err)
		}
		if job.Status != "queued" {
			t.Errorf("Status=%q 期望 queued", job.Status)
		}
		if job.JobID == "" {
			t.Error("JobID 为空")
		}

		// 显式注入 nil publisher 也须安全（不 spawn / 不 panic）
		m2 := coreadapter.NewMockAdapter()
		m2.SetProgressPublisher(nil, context.Background(), time.Millisecond)
		if _, err := m2.TriggerIndex(context.Background(), "ws-test-2b"); err != nil {
			t.Fatalf("nil publisher TriggerIndex error: %v", err)
		}
		time.Sleep(20 * time.Millisecond) // 给潜在 goroutine 时间；nil pub 不应 emit
	})

	// SCEN-3.3.1 / AC3
	t.Run("TEST-3.3.3: appCtx 取消后进度 goroutine 停止 emit（不泄漏）", func(t *testing.T) {
		spy := &jobProgressSpy{}
		appCtx, cancel := context.WithCancel(context.Background())
		defer cancel()
		m := coreadapter.NewMockAdapter()
		// 较大间隔 → 阶段间留出取消窗口；goroutine 绑 appCtx（非 TriggerIndex 入参 ctx）
		m.SetProgressPublisher(spy, appCtx, 40*time.Millisecond)

		// TriggerIndex 传 per-request 风格的独立 ctx —— 进度仍须由 appCtx 控制（R-reqctx）
		if _, err := m.TriggerIndex(context.Background(), "ws-test-3"); err != nil {
			t.Fatalf("TriggerIndex error: %v", err)
		}
		if !spy.waitForCount(1, 2*time.Second) {
			t.Fatal("首个 job_progress 未到达")
		}
		cancel()
		atCancel := spy.count()
		time.Sleep(200 * time.Millisecond) // 远超数个 interval
		if after := spy.count(); after > atCancel {
			t.Errorf("appCtx 取消后仍有新事件：cancel 时 %d → 之后 %d（goroutine 未退出）", atCancel, after)
		}
	})
}
