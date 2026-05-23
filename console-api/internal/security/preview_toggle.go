package security

import (
	"fmt"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter/contractv1"
)

// MaybeRedactPreview 给 handler 用的 redaction helper（§5.3 / AC4）：
//   - cfg.PreviewEnabled=true → 直接返原对象（preview 已显式开启）
//   - cfg.PreviewEnabled=false（默认）→ 清空 preview 字段后返**modified shallow
//     copy**（不 mutate 原对象，便于 caller 复用入参）
//   - redaction 失败 fail-closed：返 nil + error（caller 拒返数据，不降级返原文）
//
// 适用类型（Contract v1 含 preview 字段对象 + 切片）：
//   - contractv1.SearchResult / *SearchResult / []SearchResult — chunk_text_preview
//   - contractv1.SourceChunk  / *SourceChunk  / []SourceChunk  — chunk_text_preview
//   - contractv1.MemoryItem   / *MemoryItem   / []MemoryItem   — content_preview
//
// 未识别类型 → fail-closed（spec §3 preview 模块字面：redaction 失败拒返数据
// 而非降级返原文；未识别意味着无法判定有无敏感 preview）。nil 直接返 nil。
//
// 该函数仅做应用层"preview 开关"控制；与 Core 侧 secret redaction 不混。
func MaybeRedactPreview(cfg *Config, resp any) (any, error) {
	if cfg == nil {
		return nil, fmt.Errorf("MaybeRedactPreview: nil cfg (fail-closed)")
	}
	if cfg.PreviewEnabled {
		return resp, nil
	}
	if resp == nil {
		return nil, nil
	}

	switch v := resp.(type) {
	case contractv1.SearchResult:
		v.ChunkTextPreview = ""
		return v, nil
	case *contractv1.SearchResult:
		if v == nil {
			return nil, nil
		}
		out := *v
		out.ChunkTextPreview = ""
		return &out, nil
	case []contractv1.SearchResult:
		out := make([]contractv1.SearchResult, len(v))
		for i := range v {
			out[i] = v[i]
			out[i].ChunkTextPreview = ""
		}
		return out, nil

	case contractv1.SourceChunk:
		v.ChunkTextPreview = ""
		return v, nil
	case *contractv1.SourceChunk:
		if v == nil {
			return nil, nil
		}
		out := *v
		out.ChunkTextPreview = ""
		return &out, nil
	case []contractv1.SourceChunk:
		out := make([]contractv1.SourceChunk, len(v))
		for i := range v {
			out[i] = v[i]
			out[i].ChunkTextPreview = ""
		}
		return out, nil

	case contractv1.MemoryItem:
		v.ContentPreview = ""
		return v, nil
	case *contractv1.MemoryItem:
		if v == nil {
			return nil, nil
		}
		out := *v
		out.ContentPreview = ""
		return &out, nil
	case []contractv1.MemoryItem:
		out := make([]contractv1.MemoryItem, len(v))
		for i := range v {
			out[i] = v[i]
			out[i].ContentPreview = ""
		}
		return out, nil

	default:
		return nil, fmt.Errorf("MaybeRedactPreview: unsupported type %T (fail-closed; add explicit case in security/preview_toggle.go before exposing in handler)", resp)
	}
}
