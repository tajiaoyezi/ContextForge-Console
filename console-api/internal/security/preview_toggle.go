package security

// MaybeRedactPreview 给 handler 用的 redaction helper（§5.3 / AC4）：
//   - cfg.PreviewEnabled=true → 直接返原对象
//   - cfg.PreviewEnabled=false（默认）→ 清空 preview 字段后返 modified shallow
//     copy（不 mutate 原对象）
//   - redaction 失败 fail-closed：返 nil + error（caller 拒返数据，不降级返原文）
//
// 适用类型：contractv1.SearchResult / SourceChunk / MemoryItem（及其指针 / 切片）。
//
// RED skeleton: 待 GREEN 阶段实现 type switch + shallow copy + fail-closed。
func MaybeRedactPreview(cfg *Config, resp any) (any, error) {
	panic("security.MaybeRedactPreview: not implemented (RED skeleton — see GREEN commit)")
}
