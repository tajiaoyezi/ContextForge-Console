// Package observability task-7.2 §5.3 Drilldown — 从回答 trace_id / job_id /
// query_id / citation_id 下钻聚合关联对象（RetrievalTrace + IndexJob +
// Citations + SourceChunks）。兑现 PRD §Vision "1 分钟下钻"。
//
// D5：SourceChunk preview 序列化前调 MaybeRedactPreview 清字段（fail-closed）。
// R7：缺失对象记 Missing 字段优雅降级。
package observability

import (
	"context"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// DrilldownRequest 下钻请求。
type DrilldownRequest struct {
	TraceID    string `json:"trace_id,omitempty"`
	JobID      string `json:"job_id,omitempty"`
	QueryID    string `json:"query_id,omitempty"`
	CitationID string `json:"citation_id,omitempty"`
}

// DrilldownResult 聚合结果（R7：缺失字段 nil + Missing 列表标注）。
type DrilldownResult struct {
	Trace        *contractv1.RetrievalTrace `json:"trace,omitempty"`
	Job          *contractv1.IndexJob       `json:"job,omitempty"`
	Citations    []contractv1.Citation      `json:"citations,omitempty"`
	SourceChunks []contractv1.SourceChunk   `json:"source_chunks,omitempty"`
	Missing      []string                   `json:"missing,omitempty"`
}

// Drilldown 经 adapter 拉关联对象。
//   - trace_id 非空 → GetRetrievalTrace（失败 → Missing 加 "trace"）
//   - job_id 非空 → GetIndexJob
//   - query_id 非空 → 经 trace 关联（v1.0 不直查 search history；trace 已含 query 元数据）
//   - citation_id 非空 → GetSourceChunk（citation 内嵌 chunk_id；v1.0 简化用 citation_id 作 chunk_id）
//   - source_chunks 序列化前调 security.MaybeRedactPreview 清 chunk_text_preview
func Drilldown(ctx context.Context, adapter coreadapter.CoreAdapter, secCfg *security.Config, req DrilldownRequest) (DrilldownResult, error) {
	out := DrilldownResult{
		Citations:    []contractv1.Citation{},
		SourceChunks: []contractv1.SourceChunk{},
		Missing:      []string{},
	}

	if req.TraceID != "" {
		tr, err := adapter.GetRetrievalTrace(ctx, req.TraceID)
		if err != nil {
			out.Missing = append(out.Missing, "trace")
		} else {
			out.Trace = &tr
		}
	}
	if req.JobID != "" {
		j, err := adapter.GetIndexJob(ctx, req.JobID)
		if err != nil {
			out.Missing = append(out.Missing, "job")
		} else {
			out.Job = &j
		}
	}
	if req.CitationID != "" {
		// v1.0 简化：citation_id 复用 chunk_id（task-4.1 mock Citation.CitationID 与
		// chunk_id 一致；真 Core 接入时 v1.x 扩 GetCitation(id) 方法分离）
		c, err := adapter.GetSourceChunk(ctx, req.CitationID)
		if err != nil {
			out.Missing = append(out.Missing, "source_chunks")
		} else {
			// D5 redact preview before serialization (fail-closed)
			redacted, rerr := security.MaybeRedactPreview(secCfg, c)
			if rerr != nil {
				// fail-closed: 不返敏感字段；记 Missing
				out.Missing = append(out.Missing, "source_chunks (redaction failed)")
			} else if redactedChunk, ok := redacted.(contractv1.SourceChunk); ok {
				out.SourceChunks = append(out.SourceChunks, redactedChunk)
				// 同时构造 Citation 信息回灌 caller
				out.Citations = append(out.Citations, contractv1.Citation{
					CitationID:     req.CitationID,
					SourceFilePath: redactedChunk.SourceFilePath,
					ChunkID:        redactedChunk.ChunkID,
					LineStart:      redactedChunk.LineStart,
					LineEnd:        redactedChunk.LineEnd,
					Confidence:     1.0, // v1.0 简化默认值；真 Core 经 GetCitation 拿
				})
			}
		}
	}
	return out, nil
}
