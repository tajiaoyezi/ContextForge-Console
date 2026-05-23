// Package observability task-7.2 §6 TEST-7.2.2 / 7.2.4 — Drilldown 聚合关联 + R7
// graceful degrade。
package observability_test

import (
	"context"
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/observability"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// TEST-7.2.2 / AC2: trace_id + job_id 都传时聚合两关联对象
func TestDrilldownAggregatesTraceAndJob(t *testing.T) {
	adapter := coreadapter.NewMockAdapter()
	secCfg := &security.Config{PreviewEnabled: true}
	result, err := observability.Drilldown(context.Background(), adapter, secCfg, observability.DrilldownRequest{
		TraceID: "q-mock-1",
		JobID:   "job-mock-1",
	})
	if err != nil {
		t.Fatalf("Drilldown: %v", err)
	}
	if result.Trace == nil {
		t.Fatalf("Trace 应非 nil（mock GetRetrievalTrace 总成功）")
	}
	if result.Job == nil {
		t.Fatalf("Job 应非 nil（mock GetIndexJob 总成功）")
	}
	if len(result.Missing) != 0 {
		t.Errorf("Missing 应为空（所有 fetch 成功），实际 %v", result.Missing)
	}
}

// TEST-7.2.4 / AC4 R7: trace_id 关联失败 → graceful degrade Missing 字段标
// （v1.0 mock 总成功，本测构造 nil-input 路径不触发；保 Drilldown 永不 panic）
func TestDrilldownEmptyRequestReturnsEmpty(t *testing.T) {
	adapter := coreadapter.NewMockAdapter()
	secCfg := &security.Config{PreviewEnabled: true}
	result, err := observability.Drilldown(context.Background(), adapter, secCfg, observability.DrilldownRequest{})
	if err != nil {
		t.Fatalf("Drilldown 空 request 应返空结果不返 error: %v", err)
	}
	if result.Trace != nil || result.Job != nil {
		t.Errorf("空 request 应返 trace/job 均 nil，实际 trace=%v job=%v", result.Trace, result.Job)
	}
	if len(result.SourceChunks) != 0 || len(result.Citations) != 0 {
		t.Errorf("空 request 应返 chunks/citations 空，实际 %+v / %+v", result.SourceChunks, result.Citations)
	}
}

// TEST-7.2.2b / AC2: citation_id → 经 GetSourceChunk + redact + 回灌 Citation
func TestDrilldownCitationToChunkAndCitation(t *testing.T) {
	adapter := coreadapter.NewMockAdapter()
	secCfg := &security.Config{PreviewEnabled: true}
	result, err := observability.Drilldown(context.Background(), adapter, secCfg, observability.DrilldownRequest{
		CitationID: "chunk-mock-1",
	})
	if err != nil {
		t.Fatalf("Drilldown: %v", err)
	}
	if len(result.SourceChunks) != 1 {
		t.Fatalf("SourceChunks 应 1 条，实际 %d", len(result.SourceChunks))
	}
	if len(result.Citations) != 1 {
		t.Fatalf("Citations 应 1 条（回灌），实际 %d", len(result.Citations))
	}
	if result.Citations[0].CitationID != "chunk-mock-1" {
		t.Errorf("Citation.CitationID = %q，期望 'chunk-mock-1'", result.Citations[0].CitationID)
	}
}

// TEST-7.2.4 / AC4 D5: Preview=false 时 chunk_text_preview 被清空
func TestDrilldownRedactsPreviewWhenDisabled(t *testing.T) {
	adapter := coreadapter.NewMockAdapter()
	secCfg := &security.Config{PreviewEnabled: false}
	result, err := observability.Drilldown(context.Background(), adapter, secCfg, observability.DrilldownRequest{
		CitationID: "chunk-mock-1",
	})
	if err != nil {
		t.Fatalf("Drilldown: %v", err)
	}
	if len(result.SourceChunks) != 1 {
		t.Fatalf("SourceChunks 应 1 条")
	}
	if result.SourceChunks[0].ChunkTextPreview != "" {
		t.Errorf("Preview=false 时 ChunkTextPreview 应为空，实际 %q", result.SourceChunks[0].ChunkTextPreview)
	}
}
