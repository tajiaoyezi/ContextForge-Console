package jobs

import (
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
)

// progress.go 是 SSE 进度事件 publish helper（spec §3 模块 progress publisher）。
//
// 事件结构对齐 contractv1.ObservabilityEvent must-have 字段；payload（stage /
// percent / failed_files / error_message 等）经 Message 字段携带（v1.0 简洁
// 编码，v1.x 升 metadata jsonb 字段）。event_type 6 种：
//
//   - job_created    Service.CreateIndexJob 创建后发
//   - job_progress   reconciler tick 或 service 自调发 stage 推进
//   - job_failed     reconciler 同步 Core failed 或 service 自调发
//   - job_succeeded  reconciler 同步 Core succeeded
//   - job_cancelled  Service.CancelIndexJob 走完后发
//   - job_stale      reconciler 心跳超 TTL 检测发（R5 缓解）

// PublishCreated 推 job_created 事件（CreateIndexJob 后调）。
func PublishCreated(hub *observability.Hub, jobID string) {
	// RED 占位：GREEN 阶段填 hub.Publish(ObservabilityEvent{EventType:"job_created", ...})
	_ = hub
	_ = jobID
}

// PublishProgress 推 job_progress 事件 stage + percent（reconciler tick / service 自调发）。
func PublishProgress(hub *observability.Hub, jobID, stage string, percent int) {
	// RED 占位：GREEN 阶段填 hub.Publish(ObservabilityEvent{EventType:"job_progress", Message:"stage=parse percent=50", ...})
	_ = hub
	_ = jobID
	_ = stage
	_ = percent
}

// PublishFailed 推 job_failed 事件 stage + errMsg + failedFiles。
func PublishFailed(hub *observability.Hub, jobID, stage, errMsg string, failedFiles []string) {
	// RED 占位
	_ = hub
	_ = jobID
	_ = stage
	_ = errMsg
	_ = failedFiles
}

// PublishSucceeded 推 job_succeeded 事件。
func PublishSucceeded(hub *observability.Hub, jobID string) {
	// RED 占位
	_ = hub
	_ = jobID
}

// PublishCancelled 推 job_cancelled 事件。
func PublishCancelled(hub *observability.Hub, jobID string) {
	// RED 占位
	_ = hub
	_ = jobID
}

// PublishStale 推 job_stale 事件（心跳超 TTL 时 reconciler 调；R5 缓解 — UI
// 据此显示"最后同步时间"）。
func PublishStale(hub *observability.Hub, jobID string, lastHeartbeat time.Time) {
	// RED 占位
	_ = hub
	_ = jobID
	_ = lastHeartbeat
}
