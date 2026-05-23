package jobs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/jobs"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

func init() { gin.SetMode(gin.TestMode) }

// ──── test helpers ────

// testHub 建一个不跑 mock-heartbeat ticker 的 Hub（1h interval 避 noise）。
func testHub(t *testing.T) *observability.Hub {
	t.Helper()
	return observability.NewHub(context.Background(), observability.WithTickerInterval(time.Hour))
}

// testService 装配 Mock adapter + InMemoryJobsStore + Hub + Config。
func testService(t *testing.T, adapter coreadapter.CoreAdapter, hub *observability.Hub) (*jobs.Service, store.JobsStore) {
	t.Helper()
	s := store.NewInMemoryJobsStore()
	cfg := &jobs.Config{ReconcileInterval: time.Hour, HeartbeatTTL: time.Minute}
	return jobs.NewService(adapter, s, hub, cfg), s
}

// callCounterAdapter 内嵌 *MockAdapter 提升其余方法，覆写 4 个本 task 用的方法
// 加 call counter（TEST-3.1.6 D1 唯一边界证据）。
type callCounterAdapter struct {
	*coreadapter.MockAdapter
	triggerCalls    int64
	cancelCalls     int64
	getCalls        int64
	listActiveCalls int64
}

func (c *callCounterAdapter) TriggerIndex(ctx context.Context, wsID string) (contractv1.IndexJob, error) {
	atomic.AddInt64(&c.triggerCalls, 1)
	return c.MockAdapter.TriggerIndex(ctx, wsID)
}

func (c *callCounterAdapter) CancelIndex(ctx context.Context, jobID string) error {
	atomic.AddInt64(&c.cancelCalls, 1)
	return c.MockAdapter.CancelIndex(ctx, jobID)
}

func (c *callCounterAdapter) GetIndexJob(ctx context.Context, jobID string) (contractv1.IndexJob, error) {
	atomic.AddInt64(&c.getCalls, 1)
	return c.MockAdapter.GetIndexJob(ctx, jobID)
}

func (c *callCounterAdapter) ListActiveIndexJobs(ctx context.Context) ([]contractv1.IndexJob, error) {
	atomic.AddInt64(&c.listActiveCalls, 1)
	return c.MockAdapter.ListActiveIndexJobs(ctx)
}

var _ coreadapter.CoreAdapter = (*callCounterAdapter)(nil)

// stubGetAdapter 内嵌 *MockAdapter 覆写 GetIndexJob 返预设状态（reconciler
// 对账测试用：模拟 Core 已结束但 store 仍 running 的场景）。
type stubGetAdapter struct {
	*coreadapter.MockAdapter
	overrideJob *contractv1.IndexJob
}

func (s *stubGetAdapter) GetIndexJob(ctx context.Context, jobID string) (contractv1.IndexJob, error) {
	if s.overrideJob != nil && s.overrideJob.JobID == jobID {
		return *s.overrideJob, nil
	}
	return s.MockAdapter.GetIndexJob(ctx, jobID)
}

func (s *stubGetAdapter) ListActiveIndexJobs(ctx context.Context) ([]contractv1.IndexJob, error) {
	// 模拟 Core 已结束：active 列表空（store 仍 running 的会被 reconciler 同步终态）
	return []contractv1.IndexJob{}, nil
}

var _ coreadapter.CoreAdapter = (*stubGetAdapter)(nil)

func timePtr(t time.Time) *time.Time { return &t }

// ────────── SCEN-3.1.1 / TEST-3.1.1 (AC1): State machine + CreateIndexJob + handler ──────────

func TestStateMachineAndCreate(t *testing.T) {
	t.Run("TEST-3.1.1a: CanTransition 5 状态合法转移完整矩阵", func(t *testing.T) {
		cases := []struct {
			from, to jobs.IndexJobState
			want     bool
		}{
			// queued → running / cancelled 合法；其余非法
			{jobs.StateQueued, jobs.StateRunning, true},
			{jobs.StateQueued, jobs.StateCancelled, true},
			{jobs.StateQueued, jobs.StateSucceeded, false},
			{jobs.StateQueued, jobs.StateFailed, false},
			{jobs.StateQueued, jobs.StateQueued, false},
			// running → succeeded / failed / cancelled 合法；其余非法
			{jobs.StateRunning, jobs.StateSucceeded, true},
			{jobs.StateRunning, jobs.StateFailed, true},
			{jobs.StateRunning, jobs.StateCancelled, true},
			{jobs.StateRunning, jobs.StateQueued, false},
			{jobs.StateRunning, jobs.StateRunning, false},
			// 终态 (succeeded/failed/cancelled) 任意 to 都返 false
			{jobs.StateSucceeded, jobs.StateQueued, false},
			{jobs.StateSucceeded, jobs.StateRunning, false},
			{jobs.StateSucceeded, jobs.StateFailed, false},
			{jobs.StateFailed, jobs.StateRunning, false},
			{jobs.StateFailed, jobs.StateQueued, false},
			{jobs.StateCancelled, jobs.StateRunning, false},
			{jobs.StateCancelled, jobs.StateQueued, false},
		}
		for _, c := range cases {
			got := jobs.CanTransition(c.from, c.to)
			if got != c.want {
				t.Errorf("CanTransition(%q → %q) = %v, want %v", c.from, c.to, got, c.want)
			}
		}
	})

	t.Run("TEST-3.1.1b: Service.CreateIndexJob 返 IndexJob.Status=queued + 落 store + TriggerSource=console", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, jobsStore := testService(t, adapter, hub)

		job, err := svc.CreateIndexJob(context.Background(), "ws-test", "console")
		if err != nil {
			t.Fatalf("CreateIndexJob err: %v", err)
		}
		if job.Status != "queued" {
			t.Fatalf("期望 Status=queued，实际 %q", job.Status)
		}
		if job.WorkspaceID != "ws-test" {
			t.Fatalf("期望 WorkspaceID=ws-test，实际 %q", job.WorkspaceID)
		}
		if job.TriggerSource != "console" {
			t.Fatalf("期望 TriggerSource=console，实际 %q", job.TriggerSource)
		}
		// 落 store 验证
		rec, err := jobsStore.GetByID(context.Background(), job.JobID)
		if err != nil {
			t.Fatalf("store.GetByID err: %v", err)
		}
		if rec.JobID != job.JobID || rec.TriggerSource != "console" {
			t.Fatalf("store record 与返回 job 不一致 (rec=%+v, job=%+v)", rec, job)
		}
	})

	t.Run("TEST-3.1.1c: handler POST /api/v1/jobs 200 + body 含 job_id/status/trigger_source", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, _ := testService(t, adapter, hub)

		r := gin.New()
		rg := r.Group("/api/v1")
		jobs.RegisterRoutes(rg, svc, &security.Config{})

		body := strings.NewReader(`{"workspace_id":"ws-test"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d，body=%s", rec.Code, rec.Body.String())
		}
		var resp map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("body 非 JSON: %v (%s)", err, rec.Body.String())
		}
		if jid, _ := resp["job_id"].(string); jid == "" {
			t.Fatalf("响应缺 job_id：%v", resp)
		}
		if resp["status"] != "queued" {
			t.Fatalf("期望 status=queued，实际 %v", resp["status"])
		}
		if resp["trigger_source"] != "console" {
			t.Fatalf("期望 trigger_source=console，实际 %v", resp["trigger_source"])
		}
	})
}

// ────────── SCEN-3.1.2 / TEST-3.1.2 (AC2): trigger_source 三态落库 ──────────

func TestTriggerSourceThreeStates(t *testing.T) {
	t.Run("TEST-3.1.2: trigger_source 三态 console/core/console-retry 落库 + ListIndexJobs 返字段", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, jobsStore := testService(t, adapter, hub)
		ctx := context.Background()

		// console
		consoleJob, err := svc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		if consoleJob.TriggerSource != "console" {
			t.Fatalf("console.TriggerSource=%q", consoleJob.TriggerSource)
		}

		// core (reconciler 发现外部任务时的语义；service 接 trigger_source 参数即可)
		coreJob, err := svc.CreateIndexJob(ctx, "ws-1", "core")
		if err != nil {
			t.Fatal(err)
		}
		if coreJob.TriggerSource != "core" {
			t.Fatalf("core.TriggerSource=%q", coreJob.TriggerSource)
		}

		// console-retry: 先 fail 一个，再 retry
		failedJob, err := svc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		if err := jobsStore.UpdateStatus(ctx, failedJob.JobID, "failed"); err != nil {
			t.Fatal(err)
		}
		retried, err := svc.RetryIndexJob(ctx, failedJob.JobID)
		if err != nil {
			t.Fatalf("RetryIndexJob err: %v", err)
		}
		if retried.TriggerSource != "console-retry" {
			t.Fatalf("retried.TriggerSource=%q", retried.TriggerSource)
		}
		// retry_of 字段落库
		retriedRec, err := jobsStore.GetByID(ctx, retried.JobID)
		if err != nil {
			t.Fatal(err)
		}
		if retriedRec.RetryOf == nil || *retriedRec.RetryOf != failedJob.JobID {
			t.Fatalf("retry_of 应为 %q，实际 %v", failedJob.JobID, retriedRec.RetryOf)
		}

		// ListIndexJobs 返字段含 trigger_source
		list, err := svc.ListIndexJobs(ctx, jobs.ListFilter{WorkspaceID: "ws-1"})
		if err != nil {
			t.Fatal(err)
		}
		if len(list) < 4 { // console + core + failed + retried
			t.Fatalf("List 返 %d，期望 ≥4", len(list))
		}
		sources := map[string]int{}
		for _, j := range list {
			sources[j.TriggerSource]++
		}
		if sources["console"] < 2 {
			t.Fatalf("console 计数 %d，期望 ≥2", sources["console"])
		}
		if sources["core"] < 1 {
			t.Fatalf("core 计数 %d，期望 ≥1", sources["core"])
		}
		if sources["console-retry"] < 1 {
			t.Fatalf("console-retry 计数 %d，期望 ≥1", sources["console-retry"])
		}
	})
}

// ────────── SCEN-3.1.3 / TEST-3.1.3 (AC3): SSE 进度推送 ──────────

func TestProgressEvents(t *testing.T) {
	t.Run("TEST-3.1.3a: CreateIndexJob → Hub 收 job_created 事件 + job_id/source 字段", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, _ := testService(t, adapter, hub)

		client := hub.Subscribe()
		defer hub.Unsubscribe(client)

		_, err := svc.CreateIndexJob(context.Background(), "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}

		select {
		case evt := <-client.Send:
			if evt.EventType != "job_created" {
				t.Fatalf("期望 event_type=job_created，实际 %q", evt.EventType)
			}
			if evt.Source != "jobs" {
				t.Fatalf("期望 source=jobs，实际 %q", evt.Source)
			}
			if evt.JobID == nil || *evt.JobID == "" {
				t.Fatal("job_id 应非空")
			}
			if evt.Timestamp.IsZero() {
				t.Fatal("timestamp 应非零")
			}
		case <-time.After(500 * time.Millisecond):
			t.Fatal("CreateIndexJob 后 500ms 内未收到 job_created 事件")
		}
	})

	t.Run("TEST-3.1.3b: PublishProgress → Hub 收 job_progress 事件 + stage/percent 字段", func(t *testing.T) {
		hub := testHub(t)

		client := hub.Subscribe()
		defer hub.Unsubscribe(client)

		jobs.PublishProgress(hub, "job-test", "parse", 50)

		select {
		case evt := <-client.Send:
			if evt.EventType != "job_progress" {
				t.Fatalf("期望 event_type=job_progress，实际 %q", evt.EventType)
			}
			if !strings.Contains(evt.Message, "parse") {
				t.Fatalf("message 应含 stage=parse: %q", evt.Message)
			}
			if !strings.Contains(evt.Message, "50") {
				t.Fatalf("message 应含 percent=50: %q", evt.Message)
			}
			if evt.JobID == nil || *evt.JobID != "job-test" {
				t.Fatalf("job_id 应=job-test，实际 %v", evt.JobID)
			}
		case <-time.After(200 * time.Millisecond):
			t.Fatal("PublishProgress 后 200ms 内未收到 job_progress 事件")
		}
	})

	t.Run("TEST-3.1.3c: PublishFailed → Hub 收 job_failed 事件 + error/failed_files + severity=error", func(t *testing.T) {
		hub := testHub(t)

		client := hub.Subscribe()
		defer hub.Unsubscribe(client)

		jobs.PublishFailed(hub, "job-test", "embed", "OOM", []string{"a.go", "b.go"})

		select {
		case evt := <-client.Send:
			if evt.EventType != "job_failed" {
				t.Fatalf("期望 event_type=job_failed，实际 %q", evt.EventType)
			}
			if !strings.Contains(evt.Message, "embed") {
				t.Fatalf("message 应含 stage=embed: %q", evt.Message)
			}
			if !strings.Contains(evt.Message, "OOM") {
				t.Fatalf("message 应含 errMsg=OOM: %q", evt.Message)
			}
			if evt.Severity != "error" {
				t.Fatalf("期望 severity=error，实际 %q", evt.Severity)
			}
		case <-time.After(200 * time.Millisecond):
			t.Fatal("PublishFailed 后 200ms 内未收到 job_failed 事件")
		}
	})
}

// ────────── SCEN-3.1.4 / TEST-3.1.4 (AC4): Cancel + Retry ──────────

func TestCancelAndRetry(t *testing.T) {
	t.Run("TEST-3.1.4a: CancelIndexJob queued → 走完 + Hub publish job_cancelled + store status=cancelled", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, jobsStore := testService(t, adapter, hub)
		ctx := context.Background()

		client := hub.Subscribe()
		defer hub.Unsubscribe(client)

		job, err := svc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		// 排空 job_created 事件
		select {
		case <-client.Send:
		case <-time.After(200 * time.Millisecond):
		}

		if err := svc.CancelIndexJob(ctx, job.JobID); err != nil {
			t.Fatalf("CancelIndexJob err: %v", err)
		}

		// 收 job_cancelled 事件
		sawCancelled := false
		deadline := time.After(300 * time.Millisecond)
	loop:
		for {
			select {
			case evt := <-client.Send:
				if evt.EventType == "job_cancelled" {
					sawCancelled = true
					break loop
				}
			case <-deadline:
				break loop
			}
		}
		if !sawCancelled {
			t.Fatal("CancelIndexJob 后未收到 job_cancelled 事件")
		}

		// store 状态变 cancelled
		rec, err := jobsStore.GetByID(ctx, job.JobID)
		if err != nil {
			t.Fatal(err)
		}
		if rec.Status != "cancelled" {
			t.Fatalf("期望 store.status=cancelled，实际 %q", rec.Status)
		}
	})

	t.Run("TEST-3.1.4b: CancelIndexJob 终态 → 拒（CanTransition false）", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, jobsStore := testService(t, adapter, hub)
		ctx := context.Background()

		job, err := svc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		// 手动改成 succeeded 终态
		if err := jobsStore.UpdateStatus(ctx, job.JobID, "succeeded"); err != nil {
			t.Fatal(err)
		}

		err = svc.CancelIndexJob(ctx, job.JobID)
		if err == nil {
			t.Fatal("终态 cancel 应返 error，实际 nil")
		}
	})

	t.Run("TEST-3.1.4c: RetryIndexJob failed → 新 jobID + retry_of 字段；原 jobID 状态不变", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, jobsStore := testService(t, adapter, hub)
		ctx := context.Background()

		job, err := svc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		if err := jobsStore.UpdateStatus(ctx, job.JobID, "failed"); err != nil {
			t.Fatal(err)
		}

		retried, err := svc.RetryIndexJob(ctx, job.JobID)
		if err != nil {
			t.Fatalf("RetryIndexJob err: %v", err)
		}
		if retried.JobID == job.JobID {
			t.Fatalf("retried.JobID 应不同于原 jobID (%q == %q)", retried.JobID, job.JobID)
		}
		if retried.TriggerSource != "console-retry" {
			t.Fatalf("trigger_source=%q，期望 console-retry", retried.TriggerSource)
		}
		// 原 job 状态保持 failed
		orig, err := jobsStore.GetByID(ctx, job.JobID)
		if err != nil {
			t.Fatal(err)
		}
		if orig.Status != "failed" {
			t.Fatalf("原 job status 被改：期望 failed，实际 %q", orig.Status)
		}
		// 新 job retry_of 字段
		retriedRec, err := jobsStore.GetByID(ctx, retried.JobID)
		if err != nil {
			t.Fatal(err)
		}
		if retriedRec.RetryOf == nil || *retriedRec.RetryOf != job.JobID {
			t.Fatalf("retry_of 应为 %q，实际 %v", job.JobID, retriedRec.RetryOf)
		}
	})

	t.Run("TEST-3.1.4d: RetryIndexJob 非 failed 任务 → 拒", func(t *testing.T) {
		hub := testHub(t)
		adapter := coreadapter.NewMockAdapter()
		svc, _ := testService(t, adapter, hub)
		ctx := context.Background()

		job, err := svc.CreateIndexJob(ctx, "ws-1", "console") // status=queued
		if err != nil {
			t.Fatal(err)
		}

		_, err = svc.RetryIndexJob(ctx, job.JobID)
		if err == nil {
			t.Fatal("非 failed 任务 retry 应返 error，实际 nil")
		}
	})
}

// ────────── SCEN-3.1.5 / TEST-3.1.5 (AC5): Reconciler 对账 + 心跳 TTL ──────────

func TestReconcilerDriftAndHeartbeat(t *testing.T) {
	t.Run("TEST-3.1.5a: Reconciler.Tick — store running 但 Core 已 succeeded → 同步终态 + last_synced_at 填", func(t *testing.T) {
		hub := testHub(t)
		mock := coreadapter.NewMockAdapter()
		s := store.NewInMemoryJobsStore()
		cfg := &jobs.Config{ReconcileInterval: time.Hour, HeartbeatTTL: time.Minute}

		// 1. 创建任务（落 store queued）
		ctx := context.Background()
		bootstrapSvc := jobs.NewService(mock, s, hub, cfg)
		job, err := bootstrapSvc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		// 2. 改 store 状态为 running（模拟 Core 进度）
		if err := s.UpdateStatus(ctx, job.JobID, "running"); err != nil {
			t.Fatal(err)
		}

		// 3. 用 stub adapter 模拟 Core 已 succeeded（ListActiveIndexJobs 空 +
		//    GetIndexJob 返 succeeded）
		stub := &stubGetAdapter{
			MockAdapter: mock,
			overrideJob: &contractv1.IndexJob{
				JobID:        job.JobID,
				WorkspaceID:  job.WorkspaceID,
				Status:       "succeeded",
				FinishedAt:   timePtr(time.Now()),
				Availability: contractv1.FieldAvailability{Object: "IndexJob"},
			},
		}
		svcWithStub := jobs.NewService(stub, s, hub, cfg)
		rec := jobs.NewReconciler(svcWithStub, jobs.WithTickInterval(time.Hour))

		client := hub.Subscribe()
		defer hub.Unsubscribe(client)

		rec.Tick(ctx)

		synced, err := s.GetByID(ctx, job.JobID)
		if err != nil {
			t.Fatal(err)
		}
		if synced.Status != "succeeded" {
			t.Fatalf("reconciler tick 后 store.status=%q，期望 succeeded", synced.Status)
		}
		if synced.LastSyncedAt == nil || synced.LastSyncedAt.IsZero() {
			t.Fatal("reconciler tick 后 last_synced_at 应非零")
		}
	})

	t.Run("TEST-3.1.5b: Reconciler.Tick — 心跳超 TTL → publish job_stale + last_sync_error 含 heartbeat", func(t *testing.T) {
		hub := testHub(t)
		mock := coreadapter.NewMockAdapter()
		s := store.NewInMemoryJobsStore()
		cfg := &jobs.Config{ReconcileInterval: time.Hour, HeartbeatTTL: 60 * time.Second}

		ctx := context.Background()
		svc := jobs.NewService(mock, s, hub, cfg)
		job, err := svc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		// running + heartbeat 超 60s
		if err := s.UpdateStatus(ctx, job.JobID, "running"); err != nil {
			t.Fatal(err)
		}
		oldHeartbeat := time.Now().Add(-90 * time.Second)
		if err := s.UpdateHeartbeat(ctx, job.JobID, oldHeartbeat); err != nil {
			t.Fatal(err)
		}

		rec := jobs.NewReconciler(svc, jobs.WithTickInterval(time.Hour))

		client := hub.Subscribe()
		defer hub.Unsubscribe(client)

		rec.Tick(ctx)

		// 收集所有事件 300ms 看 job_stale 是否出现
		sawStale := false
		deadline := time.After(300 * time.Millisecond)
	loop:
		for {
			select {
			case evt := <-client.Send:
				if evt.EventType == "job_stale" {
					sawStale = true
					break loop
				}
			case <-deadline:
				break loop
			}
		}
		if !sawStale {
			t.Fatal("reconciler tick 后应 publish job_stale 事件")
		}

		// last_sync_error 应填
		synced, err := s.GetByID(ctx, job.JobID)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(synced.LastSyncError, "heartbeat") {
			t.Fatalf("last_sync_error 应含 heartbeat: %q", synced.LastSyncError)
		}
	})
}

// ────────── SCEN-3.1.6 / TEST-3.1.6 (AC6): Service 经 adapter interface 不绕过 ──────────

func TestAdapterBoundary(t *testing.T) {
	t.Run("TEST-3.1.6: Service 经 adapter 唯一边界；Trigger/Cancel/Get/ListActive 都经 interface", func(t *testing.T) {
		hub := testHub(t)
		spy := &callCounterAdapter{MockAdapter: coreadapter.NewMockAdapter()}
		svc, _ := testService(t, spy, hub)
		ctx := context.Background()

		// CreateIndexJob → adapter.TriggerIndex 1 次
		job, err := svc.CreateIndexJob(ctx, "ws-1", "console")
		if err != nil {
			t.Fatal(err)
		}
		if got := atomic.LoadInt64(&spy.triggerCalls); got != 1 {
			t.Fatalf("CreateIndexJob 后 adapter.TriggerIndex 调用 %d，期望 1", got)
		}

		// CancelIndexJob → adapter.CancelIndex 1 次
		if err := svc.CancelIndexJob(ctx, job.JobID); err != nil {
			t.Fatalf("CancelIndexJob err: %v", err)
		}
		if got := atomic.LoadInt64(&spy.cancelCalls); got != 1 {
			t.Fatalf("CancelIndexJob 后 adapter.CancelIndex 调用 %d，期望 1", got)
		}

		// Reconciler.Tick → adapter.ListActiveIndexJobs 1 次
		rec := jobs.NewReconciler(svc, jobs.WithTickInterval(time.Hour))
		rec.Tick(ctx)
		if got := atomic.LoadInt64(&spy.listActiveCalls); got != 1 {
			t.Fatalf("Reconciler.Tick 后 adapter.ListActiveIndexJobs 调用 %d，期望 1", got)
		}
	})
}
