package jobs

import (
	"context"
	"log"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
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
//   - Core 重启后 store 仍 running 但 Core 已结束 → 同步终态 + publish
func (r *Reconciler) Run(ctx context.Context) {
	ticker := time.NewTicker(r.tickInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			r.Tick(ctx)
		case <-ctx.Done():
			return
		}
	}
}

// Tick 单步执行 reconcile（公开供单测逐步推进，避 ticker timing flaky；生产
// Run 内部循环也调）。
//
// 步骤：
//  1. activeFromCore = adapter.ListActiveIndexJobs(ctx)（err → log + skip）
//  2. activeFromStore = store.ListByStatus(ctx, []string{"queued","running"})
//  3. 对账 A：store running 但 Core 已结束（不在 active 列表）→
//     adapter.GetIndexJob 拉终态 + store.UpdateStatus + publish 对应事件
//  4. 对账 B：Core active 但 store 没有 → store.Create + trigger_source="core"
//     + publish job_created
//  5. 心跳 TTL：store running 且 now - last_heartbeat_at > cfg.HeartbeatTTL →
//     store.UpdateSync(last_sync_error="heartbeat_timeout") + publish job_stale
func (r *Reconciler) Tick(ctx context.Context) {
	// 1. 拉 Core active 任务
	coreActive, err := r.svc.adapter.ListActiveIndexJobs(ctx)
	if err != nil {
		log.Printf("reconciler: adapter.ListActiveIndexJobs err: %v (skip this tick)", err)
		return
	}
	coreActiveByID := make(map[string]contractv1.IndexJob, len(coreActive))
	for _, j := range coreActive {
		coreActiveByID[j.JobID] = j
	}

	// 2. 拉 store active 任务
	storeActive, err := r.svc.store.ListByStatus(ctx, []string{string(StateQueued), string(StateRunning)})
	if err != nil {
		log.Printf("reconciler: store.ListByStatus err: %v (skip this tick)", err)
		return
	}

	now := time.Now()

	// 3. 对账 A：store active 但 Core 已结束 → 同步终态 + publish
	storeActiveIDs := make(map[string]struct{}, len(storeActive))
	for _, rec := range storeActive {
		storeActiveIDs[rec.JobID] = struct{}{}
		if _, stillActive := coreActiveByID[rec.JobID]; stillActive {
			// Core 仍 active —— 跳过此 job（后续步骤 5 检查心跳）
			continue
		}
		// Core 已结束 —— 拉最新状态合并
		coreJob, err := r.svc.adapter.GetIndexJob(ctx, rec.JobID)
		if err != nil {
			log.Printf("reconciler: adapter.GetIndexJob %s err: %v (skip this job)", rec.JobID, err)
			continue
		}
		// 同步终态到 store + last_synced_at
		if err := r.svc.store.UpdateStatus(ctx, rec.JobID, coreJob.Status); err != nil {
			log.Printf("reconciler: store.UpdateStatus %s err: %v", rec.JobID, err)
			continue
		}
		_ = r.svc.store.UpdateSync(ctx, rec.JobID, "", now)
		// publish 对应事件
		switch coreJob.Status {
		case string(StateSucceeded):
			PublishSucceeded(r.svc.hub, rec.JobID)
		case string(StateFailed):
			errMsg := ""
			if coreJob.ErrorMessage != nil {
				errMsg = *coreJob.ErrorMessage
			}
			PublishFailed(r.svc.hub, rec.JobID, coreJob.Stage, errMsg, nil)
		case string(StateCancelled):
			PublishCancelled(r.svc.hub, rec.JobID)
		}
	}

	// 4. 对账 B：Core active 但 store 无 → 落 store + trigger_source="core" + publish
	for jobID, coreJob := range coreActiveByID {
		if _, ok := storeActiveIDs[jobID]; ok {
			continue
		}
		coreJob.TriggerSource = "core"
		rec := store.FromIndexJob(coreJob)
		if err := r.svc.store.Create(ctx, rec); err != nil {
			log.Printf("reconciler: store.Create (core-side discovered job %s) err: %v", jobID, err)
			continue
		}
		PublishCreated(r.svc.hub, jobID)
	}

	// 5. 心跳 TTL 检测：store running 且 now - last_heartbeat > TTL → publish stale
	for _, rec := range storeActive {
		if rec.Status != string(StateRunning) {
			continue
		}
		if rec.LastHeartbeatAt == nil {
			// 无心跳记录 → 跳过（Core 尚未推任何心跳 — 不视为 stale）
			continue
		}
		if now.Sub(*rec.LastHeartbeatAt) > r.svc.cfg.HeartbeatTTL {
			_ = r.svc.store.UpdateSync(ctx, rec.JobID, "heartbeat_timeout", now)
			PublishStale(r.svc.hub, rec.JobID, *rec.LastHeartbeatAt)
		}
	}
}
