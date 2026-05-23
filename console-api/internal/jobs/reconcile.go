package jobs

import (
	"context"
	"time"
)

// Reconciler 后台 reconcile loop（R5 缓解：Core 权威源 + 心跳/TTL 检测）。
type Reconciler struct {
	svc          *Service
	tickInterval time.Duration
}

// ReconcilerOption 是 NewReconciler 可选配置（Test API：单测注入短 tick 避
// flaky；生产 main.go 不传任何 opt，默认 svc.cfg.ReconcileInterval）。
type ReconcilerOption func(*Reconciler)

// WithTickInterval 覆盖默认 reconcile tick 间隔。
func WithTickInterval(d time.Duration) ReconcilerOption {
	return func(r *Reconciler) {
		r.tickInterval = d
	}
}

// NewReconciler 建 reconciler。opts 可选（默认 svc.cfg.ReconcileInterval）。
func NewReconciler(svc *Service, opts ...ReconcilerOption) *Reconciler {
	r := &Reconciler{
		svc:          svc,
		tickInterval: svc.cfg.ReconcileInterval,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Run 启动 reconcile 主循环（阻塞，由 main.go 在 goroutine 起；ctx Done 时退出）。
//
//   - 每 tickInterval 调 Tick(ctx) 一次
//   - Tick 内部调 adapter.ListActiveIndexJobs() 对账 store 与 Core 差异
//   - 心跳超过 cfg.HeartbeatTTL 的 running 任务 → publish job_stale
//   - 处理 Core 重启后的状态恢复：Core 已结束但 store 仍 running 的任务 →
//     同步终态 + publish 对应事件
func (r *Reconciler) Run(ctx context.Context) {
	// RED 占位：GREEN 阶段填 ticker + select { case <-ticker.C: r.Tick(ctx); case <-ctx.Done(): return }
}

// Tick 单步执行 reconcile（公开供单测逐步推进，避 ticker timing flaky；生产
// Run 内部循环也调）。
//
// 步骤（GREEN 实施）：
//  1. activeFromCore, _ := r.svc.adapter.ListActiveIndexJobs(ctx)（err → log + skip）
//  2. activeFromStore, _ := r.svc.store.ListByStatus(ctx, []string{"queued","running"})
//  3. 对账 1：store running 但 Core 已结束 → 同步终态 + publish
//  4. 对账 2：Core active 但 store 没有 → 落 store 新建 + trigger_source="core" + publish
//  5. 心跳 TTL：store running 且 now-last_heartbeat_at > cfg.HeartbeatTTL →
//     publish job_stale + 落 last_sync_error="heartbeat_timeout"
func (r *Reconciler) Tick(ctx context.Context) {
	// RED 占位
}
