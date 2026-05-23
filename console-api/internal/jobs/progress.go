package jobs

import (
	"fmt"
	"strings"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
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

// buildEvent 构造对齐 contractv1.ObservabilityEvent must-have 字段的事件实例。
// EventID 用 UnixNano 保证同一进程内全局唯一（v1.0 无跨进程聚合需求）。
func buildEvent(eventType, severity, jobID, msg string) contractv1.ObservabilityEvent {
	id := jobID // local copy 防 *string 指针共享
	return contractv1.ObservabilityEvent{
		EventID:      fmt.Sprintf("evt-jobs-%s-%d", eventType, time.Now().UnixNano()),
		EventType:    eventType,
		Severity:     severity,
		Source:       "jobs",
		Message:      msg,
		Timestamp:    time.Now(),
		JobID:        &id,
		Availability: contractv1.FieldAvailability{Object: "ObservabilityEvent"},
	}
}

// PublishCreated 推 job_created 事件（CreateIndexJob 后调）。
func PublishCreated(hub *observability.Hub, jobID string) {
	if hub == nil {
		return
	}
	hub.Publish(buildEvent("job_created", "info", jobID, "job created"))
}

// PublishProgress 推 job_progress 事件 stage + percent（reconciler tick / service 自调发）。
func PublishProgress(hub *observability.Hub, jobID, stage string, percent int) {
	if hub == nil {
		return
	}
	msg := fmt.Sprintf("stage=%s percent=%d", stage, percent)
	hub.Publish(buildEvent("job_progress", "info", jobID, msg))
}

// PublishFailed 推 job_failed 事件 stage + errMsg + failedFiles。
// failedFiles 编码为逗号分隔列表写入 Message（v1.0 简洁）。
func PublishFailed(hub *observability.Hub, jobID, stage, errMsg string, failedFiles []string) {
	if hub == nil {
		return
	}
	files := strings.Join(failedFiles, ",")
	msg := fmt.Sprintf("stage=%s error=%s failed_files=[%s]", stage, errMsg, files)
	hub.Publish(buildEvent("job_failed", "error", jobID, msg))
}

// PublishSucceeded 推 job_succeeded 事件。
func PublishSucceeded(hub *observability.Hub, jobID string) {
	if hub == nil {
		return
	}
	hub.Publish(buildEvent("job_succeeded", "info", jobID, "job succeeded"))
}

// PublishCancelled 推 job_cancelled 事件。
func PublishCancelled(hub *observability.Hub, jobID string) {
	if hub == nil {
		return
	}
	hub.Publish(buildEvent("job_cancelled", "info", jobID, "job cancelled"))
}

// PublishStale 推 job_stale 事件（心跳超 TTL 时 reconciler 调；R5 缓解 — UI
// 据此显示"最后同步时间"）。
func PublishStale(hub *observability.Hub, jobID string, lastHeartbeat time.Time) {
	if hub == nil {
		return
	}
	msg := fmt.Sprintf("heartbeat_timeout last_heartbeat=%s", lastHeartbeat.Format(time.RFC3339))
	hub.Publish(buildEvent("job_stale", "warning", jobID, msg))
}
