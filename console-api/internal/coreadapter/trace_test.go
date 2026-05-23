// Package coreadapter task-4.2 §6 AC1 + adapter v4 prereq 验证：
//
// AC1 (TEST-4.2.1b): MockAdapter.GetRetrievalTrace 返 contractv1.RetrievalTrace
//   含 candidate / rerank / scope_filter / final_context_count must-have 字段
package coreadapter

import (
	"context"
	"testing"
)

func TestMockGetRetrievalTrace(t *testing.T) {
	m := NewMockAdapter()
	trace, err := m.GetRetrievalTrace(context.Background(), "q-mock-1")
	if err != nil {
		t.Fatalf("GetRetrievalTrace mock err: %v", err)
	}
	if trace.TraceID == "" {
		t.Fatalf("TraceID 空 — must-have 字段缺")
	}
	if len(trace.CandidateGenerationSteps) == 0 {
		t.Fatalf("CandidateGenerationSteps 空")
	}
	if len(trace.RerankSteps) == 0 {
		t.Fatalf("RerankSteps 空")
	}
	if trace.ScopeFilterResult == "" {
		t.Fatalf("ScopeFilterResult 空")
	}
	if trace.LexicalCandidatesCount == 0 && trace.VectorCandidatesCount == 0 {
		t.Fatalf("Lexical/Vector candidates count 双零 — must-have 字段未填实")
	}
	if trace.FinalContextCount == 0 {
		t.Fatalf("FinalContextCount=0 — must-have 字段缺")
	}
}

// 不同 queryID 经 GetRetrievalTrace 返同 trace 形态（mock 确定性数据）
func TestMockGetRetrievalTraceDeterministic(t *testing.T) {
	m := NewMockAdapter()
	t1, _ := m.GetRetrievalTrace(context.Background(), "q-1")
	t2, _ := m.GetRetrievalTrace(context.Background(), "q-2")
	// query 不同 → TraceID 可不同；但 must-have 字段都应存在
	if t1.FinalContextCount == 0 || t2.FinalContextCount == 0 {
		t.Fatalf("FinalContextCount 应非零")
	}
}
