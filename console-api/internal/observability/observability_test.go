package observability_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
)

func init() { gin.SetMode(gin.TestMode) }

// ────────── SCEN-2.2.1 / TEST-2.2.1 (AC1): Hub Subscribe/Publish + mock-heartbeat
//              ticker + ctx Done 清理 + chan 满 drop ──────────

func TestHubSubscribeAndPublishHeartbeat(t *testing.T) {
	t.Run("TEST-2.2.1a: NewHub 启动后短间隔内 Publish mock-heartbeat，Subscribe 收到事件且字段对齐 must-have", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		hub := observability.NewHub(ctx, observability.WithTickerInterval(20*time.Millisecond))
		client := hub.Subscribe()
		if client == nil {
			t.Fatal("Subscribe 返 nil *Client")
		}
		defer hub.Unsubscribe(client)

		select {
		case evt := <-client.Send:
			if evt.EventType != "mock-heartbeat" {
				t.Fatalf("期望 event_type=mock-heartbeat，实际 %q", evt.EventType)
			}
			if evt.Source != "observability" {
				t.Fatalf("期望 source=observability，实际 %q", evt.Source)
			}
			if evt.EventID == "" {
				t.Fatal("event_id 为空（must-have）")
			}
			if evt.Severity == "" {
				t.Fatal("severity 为空（must-have）")
			}
			if evt.Timestamp.IsZero() {
				t.Fatal("timestamp 为零值（must-have）")
			}
			if evt.Availability.Object != "ObservabilityEvent" {
				t.Fatalf("期望 availability.Object=ObservabilityEvent，实际 %q", evt.Availability.Object)
			}
		case <-time.After(500 * time.Millisecond):
			t.Fatal("500ms 内未收到 mock-heartbeat 事件（hub 应至少 publish 一次）")
		}
	})

	t.Run("TEST-2.2.1b: 两次 Subscribe 返不同 *Client，各自 Send chan 独立", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
		c1 := hub.Subscribe()
		c2 := hub.Subscribe()
		if c1 == c2 {
			t.Fatal("两次 Subscribe 返同一 Client，应独立")
		}
		if c1.Send == nil || c2.Send == nil {
			t.Fatal("Client.Send chan 为 nil")
		}

		// 广播一次：两个 client 都应收到
		hub.Publish(contractv1.ObservabilityEvent{
			EventID:   "evt-broadcast-test",
			EventType: "test.broadcast",
			Severity:  "info",
			Source:    "test",
			Timestamp: time.Now(),
		})

		assertReceives := func(name string, c *observability.Client) {
			t.Helper()
			select {
			case evt := <-c.Send:
				if evt.EventID != "evt-broadcast-test" {
					t.Fatalf("%s: 期望 event_id=evt-broadcast-test，实际 %q", name, evt.EventID)
				}
			case <-time.After(200 * time.Millisecond):
				t.Fatalf("%s: Publish 后 200ms 内未收到广播事件", name)
			}
		}
		assertReceives("c1", c1)
		assertReceives("c2", c2)
	})

	t.Run("TEST-2.2.1c: ctx.Done 后 Client.Done 关闭（goroutine 清理 + 无 leak）", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
		client := hub.Subscribe()
		cancel()

		select {
		case <-client.Done:
			// OK
		case <-time.After(500 * time.Millisecond):
			t.Fatal("ctx Done 后 500ms 内 Client.Done 未关闭（goroutine 可能未清理）")
		}
	})

	t.Run("TEST-2.2.1d: 慢客户端 chan 满时 Publish 非阻塞 drop", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		hub := observability.NewHub(ctx, observability.WithTickerInterval(time.Hour))
		_ = hub.Subscribe() // 不消费 Send → chan 容量 32 很快满

		// Publish 200 次（远超 chan 容量）；满 chan 应被 drop，不阻塞、不 panic
		done := make(chan struct{})
		go func() {
			for i := 0; i < 200; i++ {
				hub.Publish(contractv1.ObservabilityEvent{
					EventID:   "evt-drop-test",
					EventType: "test",
					Severity:  "info",
					Source:    "test",
					Timestamp: time.Now(),
				})
			}
			close(done)
		}()
		select {
		case <-done:
			// OK
		case <-time.After(2 * time.Second):
			t.Fatal("Publish 在 chan 满时阻塞超过 2s（应非阻塞 drop）")
		}
	})
}

// ────────── SCEN-2.2.2 / TEST-2.2.2 (AC2): HealthHandler 返 JSON snapshot ──────────

func TestHealthHandler(t *testing.T) {
	t.Run("TEST-2.2.2: HealthHandler 返 200 + JSON snapshot 含 must-have 字段；未跑过 Step 时 status=unknown", func(t *testing.T) {
		probe := observability.NewHealthProbe(coreadapter.NewMockAdapter(), time.Hour, 3)
		// 未跑过 Step：默认 Status="unknown"
		snap := probe.Snapshot()
		if snap.Status != "unknown" {
			t.Fatalf("未跑过 Step 时期望 Status=unknown，实际 %q", snap.Status)
		}

		r := gin.New()
		r.GET("/health/core", observability.HealthHandler(probe))
		req := httptest.NewRequest(http.MethodGet, "/health/core", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("期望 200，实际 %d，body=%s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("body 非 JSON: %v (%s)", err, rec.Body.String())
		}
		for _, key := range []string{"status", "last_success", "last_error", "updated_at"} {
			if _, ok := body[key]; !ok {
				t.Fatalf("snapshot JSON 缺 must-have 字段 %q，body=%v", key, body)
			}
		}
		if body["status"] != "unknown" {
			t.Fatalf("期望 status=unknown，实际 %v", body["status"])
		}
	})
}

// ────────── SCEN-2.2.3 / TEST-2.2.3 (AC3): Probe offline 3 次 fail + LastSuccess
//              持久 + 恢复 online ──────────

// sequentialHealthAdapter 按预设序列返 error / ok（spec §3 R7 优雅降级 +
// R5 异常流：连续失败标 offline，LastSuccess 保留最近一次成功时间）。
type sequentialHealthAdapter struct {
	*coreadapter.MockAdapter
	sequence []error
	callIdx  int
	callMu   sync.Mutex
}

func (s *sequentialHealthAdapter) Health(ctx context.Context) (contractv1.CoreHealth, error) {
	s.callMu.Lock()
	defer s.callMu.Unlock()
	if s.callIdx >= len(s.sequence) {
		return s.MockAdapter.Health(ctx)
	}
	err := s.sequence[s.callIdx]
	s.callIdx++
	if err != nil {
		return contractv1.CoreHealth{}, err
	}
	return s.MockAdapter.Health(ctx)
}

var _ coreadapter.CoreAdapter = (*sequentialHealthAdapter)(nil)

func TestHealthProbeOfflineRecovery(t *testing.T) {
	t.Run("TEST-2.2.3: 3 次连续 fail → offline + LastError 填 + LastSuccess 持久；恢复 → online + LastSuccess 更新 + LastError 清", func(t *testing.T) {
		seq := &sequentialHealthAdapter{
			MockAdapter: coreadapter.NewMockAdapter(),
			sequence: []error{
				nil, // step 1: prime online
				errors.New("dial tcp: connection refused"),
				errors.New("dial tcp: connection refused"),
				errors.New("dial tcp: connection refused"),
				nil, // step 5: recover online
			},
		}
		probe := observability.NewHealthProbe(seq, time.Hour, 3)
		ctx := context.Background()

		// Step 1: prime online
		probe.Step(ctx)
		snap := probe.Snapshot()
		if snap.Status != "online" {
			t.Fatalf("prime 后期望 Status=online，实际 %q", snap.Status)
		}
		if snap.LastSuccess.IsZero() {
			t.Fatal("prime 后 LastSuccess 应非零")
		}
		primeLastSuccess := snap.LastSuccess

		// Step 2-4: 3 次连续 fail → offline
		probe.Step(ctx)
		probe.Step(ctx)
		probe.Step(ctx)
		snap = probe.Snapshot()
		if snap.Status != "offline" {
			t.Fatalf("3 次 fail 后期望 Status=offline，实际 %q", snap.Status)
		}
		if snap.LastError == "" {
			t.Fatal("offline 时 LastError 应非空")
		}
		if !strings.Contains(snap.LastError, "connection refused") {
			t.Fatalf("LastError 应含 'connection refused'，实际 %q", snap.LastError)
		}
		// 关键 AC3：LastSuccess 不被覆盖（持久于 offline 期）
		if !snap.LastSuccess.Equal(primeLastSuccess) {
			t.Fatalf("offline 期间 LastSuccess 被覆盖（应持久）：prime=%v offline=%v", primeLastSuccess, snap.LastSuccess)
		}

		// Step 5: recover → online + LastSuccess 更新 + LastError 清
		time.Sleep(2 * time.Millisecond) // 保证 time.Now > primeLastSuccess
		probe.Step(ctx)
		snap = probe.Snapshot()
		if snap.Status != "online" {
			t.Fatalf("recover 后期望 Status=online，实际 %q", snap.Status)
		}
		if !snap.LastSuccess.After(primeLastSuccess) {
			t.Fatalf("recover 后 LastSuccess 应大于 prime，prime=%v recover=%v", primeLastSuccess, snap.LastSuccess)
		}
		if snap.LastError != "" {
			t.Fatalf("recover 后 LastError 应清空，实际 %q", snap.LastError)
		}
	})
}

// ────────── SCEN-2.2.4 / TEST-2.2.4 (AC4): SSEHandler Content-Type + data: 行
//              + 单向推送 ──────────

// sseRecorder 包装 *httptest.ResponseRecorder + 实现 http.CloseNotifier。
// Gin v1.12 c.Stream 内部强 type-assert w.(http.CloseNotifier).CloseNotify()
// （context.go:125），原生 httptest.ResponseRecorder 不实现该接口会触发
// panic。生产环境 net/http 的 ResponseWriter 实现 CloseNotifier，故仅在
// httptest 单测层需要包装。
type sseRecorder struct {
	*httptest.ResponseRecorder
	closed chan bool
}

func newSSERecorder() *sseRecorder {
	return &sseRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		closed:           make(chan bool, 1),
	}
}

func (s *sseRecorder) CloseNotify() <-chan bool { return s.closed }

func (s *sseRecorder) closeClient() {
	select {
	case <-s.closed:
		// already closed
	default:
		close(s.closed)
	}
}

func TestSSEHandlerStream(t *testing.T) {
	t.Run("TEST-2.2.4: SSEHandler 设 Content-Type=text/event-stream + 输出 SSE data: 行含 mock-heartbeat（单向 server push，非 WebSocket）", func(t *testing.T) {
		hubCtx, hubCancel := context.WithCancel(context.Background())
		defer hubCancel()
		hub := observability.NewHub(hubCtx, observability.WithTickerInterval(10*time.Millisecond))

		r := gin.New()
		r.GET("/events", observability.SSEHandler(hub))

		req := httptest.NewRequest(http.MethodGet, "/events", nil)
		reqCtx, reqCancel := context.WithCancel(req.Context())
		req = req.WithContext(reqCtx)
		rec := newSSERecorder()

		done := make(chan struct{})
		go func() {
			r.ServeHTTP(rec, req)
			close(done)
		}()

		// 等够 ≥1 tick + 一些缓冲让 mock-heartbeat 进入 client.Send + SSE 写出
		time.Sleep(150 * time.Millisecond)
		// 双信号关流：CloseNotify 触发 c.Stream 外层退出 + reqCancel 触发 step 内 select 退出
		rec.closeClient()
		reqCancel()

		select {
		case <-done:
		case <-time.After(1 * time.Second):
			t.Fatal("SSEHandler 在 client close + reqCancel 后 1s 内未退出")
		}

		ct := rec.Header().Get("Content-Type")
		if !strings.Contains(ct, "text/event-stream") {
			t.Fatalf("期望 Content-Type 含 text/event-stream，实际 %q", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "data: ") {
			t.Fatalf("响应缺 SSE 'data: ' 行，body=%q", body)
		}
		if !strings.Contains(body, "mock-heartbeat") {
			t.Fatalf("响应缺 mock-heartbeat 事件，body=%q", body)
		}
	})
}

// ────────── SCEN-2.2.5 / TEST-2.2.5 (AC5): Probe 经 adapter.Health，不直连 Core
//              ──────────

// spyHealthAdapter 内嵌 *MockAdapter 提升其余 CoreAdapter 方法，仅覆写 Health
// 计数：证明 HealthProbe.Step 经 coreadapter 唯一边界取 Core 健康（D1）。
type spyHealthAdapter struct {
	*coreadapter.MockAdapter
	healthCalls int64
}

func (s *spyHealthAdapter) Health(ctx context.Context) (contractv1.CoreHealth, error) {
	atomic.AddInt64(&s.healthCalls, 1)
	return s.MockAdapter.Health(ctx)
}

var _ coreadapter.CoreAdapter = (*spyHealthAdapter)(nil)

func TestHealthProbeBoundary(t *testing.T) {
	t.Run("TEST-2.2.5: Probe 单步恰调 adapter.Health 1 次（经唯一边界，不直连 Core）", func(t *testing.T) {
		spy := &spyHealthAdapter{MockAdapter: coreadapter.NewMockAdapter()}
		probe := observability.NewHealthProbe(spy, time.Hour, 3)

		probe.Step(context.Background())

		if got := atomic.LoadInt64(&spy.healthCalls); got != 1 {
			t.Fatalf("期望 Step 恰调 adapter.Health 1 次，实际 %d 次", got)
		}
	})
}
