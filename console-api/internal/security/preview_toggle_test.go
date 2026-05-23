package security_test

import (
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// SCEN-2.1.4 / AC4
//
// AC4 (PRD §Constraints 安全 / §User Flow 边界场景): source/memory/log preview
// 开关可配置，关闭时不返回敏感正文（继承 Core redaction，redaction 失败
// fail-closed）。
//
// 关键断言：
//   - PreviewEnabled=false + SearchResult → ChunkTextPreview 清空 + shallow copy
//     不 mutate 原对象
//   - PreviewEnabled=false + SourceChunk → ChunkTextPreview 清空
//   - PreviewEnabled=false + MemoryItem → ContentPreview 清空
//   - PreviewEnabled=true → 直接返原对象不动
//   - 未知类型 → fail-closed nil + error
//   - 切片 → 每个 item 清空 + 不 mutate 原切片
func TestMaybeRedactPreview(t *testing.T) {
	t.Run("TEST-2.1.4: PreviewEnabled=false + SearchResult → ChunkTextPreview 清空 + shallow copy", func(t *testing.T) {
		orig := contractv1.SearchResult{
			ResultID:         "r1",
			ChunkTextPreview: "secret-chunk-preview-text",
			SourceFilePath:   "/a/b.go",
		}
		out, err := security.MaybeRedactPreview(&security.Config{PreviewEnabled: false}, orig)
		if err != nil {
			t.Fatalf("redact err: %v", err)
		}
		got, ok := out.(contractv1.SearchResult)
		if !ok {
			t.Fatalf("期望返 SearchResult，实际 %T", out)
		}
		if got.ChunkTextPreview != "" {
			t.Fatalf("PreviewEnabled=false 应清空 ChunkTextPreview，实际 %q", got.ChunkTextPreview)
		}
		if got.SourceFilePath != "/a/b.go" {
			t.Fatalf("非 preview 字段应保留，实际 SourceFilePath=%q", got.SourceFilePath)
		}
		// shallow copy 不 mutate 原对象
		if orig.ChunkTextPreview != "secret-chunk-preview-text" {
			t.Fatalf("不应 mutate 原对象，实际原 ChunkTextPreview=%q", orig.ChunkTextPreview)
		}
	})

	t.Run("TEST-2.1.4: PreviewEnabled=false + SourceChunk → ChunkTextPreview 清空", func(t *testing.T) {
		orig := contractv1.SourceChunk{
			ChunkID:          "c1",
			ChunkTextPreview: "secret-source-text",
		}
		out, err := security.MaybeRedactPreview(&security.Config{}, orig)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		got := out.(contractv1.SourceChunk)
		if got.ChunkTextPreview != "" {
			t.Fatalf("应清空，实际 %q", got.ChunkTextPreview)
		}
		if orig.ChunkTextPreview != "secret-source-text" {
			t.Fatalf("不应 mutate 原 SourceChunk")
		}
	})

	t.Run("TEST-2.1.4: PreviewEnabled=false + MemoryItem → ContentPreview 清空", func(t *testing.T) {
		orig := contractv1.MemoryItem{
			MemoryID:       "m1",
			ContentPreview: "secret-memory-content",
		}
		out, err := security.MaybeRedactPreview(&security.Config{}, orig)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		got := out.(contractv1.MemoryItem)
		if got.ContentPreview != "" {
			t.Fatalf("应清空，实际 %q", got.ContentPreview)
		}
		if orig.ContentPreview != "secret-memory-content" {
			t.Fatalf("不应 mutate 原 MemoryItem")
		}
	})

	t.Run("TEST-2.1.4: PreviewEnabled=true → 直接返原对象不动", func(t *testing.T) {
		orig := contractv1.SearchResult{ChunkTextPreview: "visible-preview"}
		out, err := security.MaybeRedactPreview(&security.Config{PreviewEnabled: true}, orig)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		got := out.(contractv1.SearchResult)
		if got.ChunkTextPreview != "visible-preview" {
			t.Fatalf("PreviewEnabled=true 不应清空，实际 %q", got.ChunkTextPreview)
		}
	})

	t.Run("TEST-2.1.4: 未知类型 → fail-closed nil + error", func(t *testing.T) {
		type unknownStruct struct {
			Preview string `json:"chunk_text_preview"`
		}
		out, err := security.MaybeRedactPreview(&security.Config{}, unknownStruct{Preview: "secret"})
		if err == nil {
			t.Fatalf("未知类型应 fail-closed 返 error，实际 nil")
		}
		if out != nil {
			t.Fatalf("fail-closed 应返 nil，实际 %v", out)
		}
	})

	t.Run("TEST-2.1.4: nil 输入 → 返 nil", func(t *testing.T) {
		out, err := security.MaybeRedactPreview(&security.Config{}, nil)
		if err != nil {
			t.Fatalf("nil 不应 error，实际 %v", err)
		}
		if out != nil {
			t.Fatalf("nil 输入应返 nil，实际 %v", out)
		}
	})

	t.Run("TEST-2.1.4: []SearchResult 切片 → 每个 item 清空 + 不 mutate 原切片", func(t *testing.T) {
		orig := []contractv1.SearchResult{
			{ResultID: "r1", ChunkTextPreview: "p1"},
			{ResultID: "r2", ChunkTextPreview: "p2"},
		}
		out, err := security.MaybeRedactPreview(&security.Config{}, orig)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		got := out.([]contractv1.SearchResult)
		if len(got) != 2 {
			t.Fatalf("切片长度应保持 2，实际 %d", len(got))
		}
		for i, item := range got {
			if item.ChunkTextPreview != "" {
				t.Fatalf("切片 item[%d] 应清空，实际 %q", i, item.ChunkTextPreview)
			}
		}
		// 原切片 item 不应被 mutate
		if orig[0].ChunkTextPreview != "p1" || orig[1].ChunkTextPreview != "p2" {
			t.Fatalf("不应 mutate 原切片：orig=%+v", orig)
		}
	})

	t.Run("TEST-2.1.4: *SearchResult 指针输入 → 返指针 shallow copy", func(t *testing.T) {
		orig := &contractv1.SearchResult{ResultID: "r1", ChunkTextPreview: "secret"}
		out, err := security.MaybeRedactPreview(&security.Config{}, orig)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		got, ok := out.(*contractv1.SearchResult)
		if !ok {
			t.Fatalf("期望返 *SearchResult，实际 %T", out)
		}
		if got.ChunkTextPreview != "" {
			t.Fatalf("应清空，实际 %q", got.ChunkTextPreview)
		}
		if orig.ChunkTextPreview != "secret" {
			t.Fatalf("不应 mutate 原指针对象")
		}
	})
}
