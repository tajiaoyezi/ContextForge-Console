package observability

import (
	"context"
	"sync"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
)

// HealthState 是 Core 健康状态 in-memory snapshot（spec §5.3）。
//
// 与 contractv1.CoreHealth 的区别：本类型是 BFF 探针缓存层（probe-based），
// 字段语义对齐 PRD §User Flow 异常流"连接状态 / 最近成功连接时间 / 错误原因"
// must-have；contractv1.CoreHealth 是 adapter 边界出参（含 ContractVersion /
// MissingMustHaveFields 等契约诊断字段）。Probe 内部把 CoreHealth 探测结果映射
// 到 HealthState。
//
// 注：spec §5.3 骨架的 HealthState 含 `mu sync.RWMutex` 字段，但 Snapshot 返
// 值拷贝会触发 `go vet copylocks`（互斥量不可拷贝）；故 mu 移到 HealthProbe
// 层守护 state，HealthState 仅承载 4 个 json 字段（json contract 不变，AC2
// 验证字段名）。
type HealthState struct {
	Status      string    `json:"status"`       // "online" / "offline" / "unknown"
	LastSuccess time.Time `json:"last_success"` // 最近一次成功探测时间（持久于 offline 期）
	LastError   string    `json:"last_error"`   // 最近一次探测失败原因（offline 时填）
	UpdatedAt   time.Time `json:"updated_at"`   // snapshot 取值时间
}

// HealthProbe 是定期探针：goroutine 每 interval 调 adapter.Health(ctx)，
// 连续 offlineThreshold 次失败 → status=offline；恢复成功 → status=online；
// LastSuccess 持久于 offline 期（保留最近一次成功时间，PRD R5 异常流"已缓存
// 只读数据仍可浏览"语义）。
type HealthProbe struct {
	adapter          coreadapter.CoreAdapter
	mu               sync.RWMutex // 守护 state + consecutiveFails
	state            HealthState
	interval         time.Duration
	offlineThreshold int
	consecutiveFails int
}

// NewHealthProbe 建探针。adapter 由 main.go 注入（task-1.2 Mock 或 task-7.1
// 真实）。初始 state.Status="unknown"（探针未跑过的语义）。
func NewHealthProbe(adapter coreadapter.CoreAdapter, interval time.Duration, offlineThreshold int) *HealthProbe {
	return &HealthProbe{
		adapter:          adapter,
		state:            HealthState{Status: "unknown"},
		interval:         interval,
		offlineThreshold: offlineThreshold,
	}
}

// Run 启动探针主循环（阻塞，由 main.go 在 goroutine 起；ctx Done 时退出）。
// 内部循环 ticker.C 触发 Step。
func (p *HealthProbe) Run(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			p.Step(ctx)
		case <-ctx.Done():
			return
		}
	}
}

// Step 单步执行一次健康探测（公开供单测逐步推进，避 ticker timing flaky；
// 生产 Run 内部循环也调）。
//
// 状态机：
//   - err == nil：consecutiveFails=0；Status="online"；LastSuccess=now；LastError=""
//   - err != nil：consecutiveFails++；LastError=err.Error()；若 ≥ offlineThreshold
//     则 Status="offline"；LastSuccess 不被覆盖（持久 — 保留最近成功时间）
//
// 未达 threshold 的失败不立即标 offline，是 PRD R5 异常流"短暂闪断不应触发离线
// 告警"的反 false-alarm 设计；累积达到 offlineThreshold 才标 offline。
func (p *HealthProbe) Step(ctx context.Context) {
	_, err := p.adapter.Health(ctx)
	now := time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		p.consecutiveFails++
		p.state.LastError = err.Error()
		if p.consecutiveFails >= p.offlineThreshold {
			p.state.Status = "offline"
		}
		// LastSuccess 不更新（持久于 offline 期）
	} else {
		p.consecutiveFails = 0
		p.state.Status = "online"
		p.state.LastSuccess = now
		p.state.LastError = ""
	}
	p.state.UpdatedAt = now
}

// Snapshot 取当前健康状态（值拷贝，不带 mutex；HealthState 不含 mu，调用方拿到
// 是数据快照，无法越过 mutex 改 probe 内部状态）。
func (p *HealthProbe) Snapshot() HealthState {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.state
}
