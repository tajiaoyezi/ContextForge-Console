// Package coreadapter — task-7.1 sentinel errors（D8 / R7：跨 Mock / HTTP /
// gRPC Adapter 一致的错误码语义；feature 层 errors.Is 判别即可，无需关心 wire
// transport 细节）。
package coreadapter

import "errors"

var (
	// ErrNotFound — 资源不存在（HTTP 404 / gRPC NotFound）。所有 adapter 在
	// "查询不存在的 ID" 路径返此 sentinel。
	ErrNotFound = errors.New("not found")

	// ErrConflict — 状态冲突（HTTP 409 / gRPC AlreadyExists / FailedPrecondition）。
	// 例：终态再 cancel / 已 pinned 再 pin。
	ErrConflict = errors.New("conflict")

	// ErrCoreUnavailable — Core 不可达（HTTP 5xx / gRPC Unavailable）。
	ErrCoreUnavailable = errors.New("core unavailable")

	// ErrNotImplemented — v1.x 留接口位（GRPCAdapter / CLI Adapter / Contract v2
	// 等 — 当前不实现）。
	ErrNotImplemented = errors.New("not implemented")

	// ErrTraceNotFound — task-4.2 GetRetrievalTrace 专用 sentinel（spec §5.3 列）。
	// 真实 Adapter (HTTPAdapter / GRPCAdapter) 在 trace 不存在时返此；Mock 始终成功。
	ErrTraceNotFound = errors.New("trace not found")
)
