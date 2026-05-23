package security

// WorkspaceAllowed 校验 workspace root path 是否在白名单（§5.3 / AC5）：
//   - cfg.WorkspaceAllowlist 空（默认）→ allow-all
//   - 非空 → path/filepath.Clean 规范化后 prefix match（在分隔符边界对齐）
//
// RED skeleton: 待 GREEN 阶段实现 Clean 规范化 + prefix match 边界对齐。
func WorkspaceAllowed(cfg *Config, rootPath string) bool {
	panic("security.WorkspaceAllowed: not implemented (RED skeleton — see GREEN commit)")
}
