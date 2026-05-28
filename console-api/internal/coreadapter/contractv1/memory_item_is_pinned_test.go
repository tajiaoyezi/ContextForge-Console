// Package contractv1 — ADR-022 D1 兼容性回归：MemoryItem.IsPinned add-only。
//
// 两个 path 都需保住：
//   - legacy: ContextForge v0.9 及更早响应无 is_pinned key → Go JSON unmarshal
//     fallback bool 零值 false（D4 兼容路径核心机制）
//   - new:    ContextForge v0.10+ 响应含 is_pinned key → 正常读到 true
package contractv1

import (
	"encoding/json"
	"testing"
)

func TestMemoryItem_UnmarshalLegacyResponse_DefaultsIsPinnedFalse(t *testing.T) {
	legacy := []byte(`{
		"memory_id":"m-1",
		"agent_scope":"global",
		"content_preview":"hello",
		"source_type":"chat",
		"source_ref":"thread-1",
		"created_at":"2026-01-01T00:00:00Z",
		"updated_at":"2026-01-01T00:00:00Z",
		"hit_count":3,
		"status":"active"
	}`)
	var item MemoryItem
	if err := json.Unmarshal(legacy, &item); err != nil {
		t.Fatalf("unmarshal legacy: %v", err)
	}
	if item.IsPinned {
		t.Fatalf("legacy 响应无 is_pinned key 应 fallback false，实得 true")
	}
}

func TestMemoryItem_UnmarshalNewResponse_ReadsIsPinned(t *testing.T) {
	fresh := []byte(`{
		"memory_id":"m-1",
		"agent_scope":"global",
		"content_preview":"hello",
		"source_type":"chat",
		"source_ref":"thread-1",
		"created_at":"2026-01-01T00:00:00Z",
		"updated_at":"2026-01-01T00:00:00Z",
		"hit_count":3,
		"status":"active",
		"is_pinned":true
	}`)
	var item MemoryItem
	if err := json.Unmarshal(fresh, &item); err != nil {
		t.Fatalf("unmarshal new: %v", err)
	}
	if !item.IsPinned {
		t.Fatalf("含 is_pinned:true 的响应应读到 true，实得 false")
	}
}
