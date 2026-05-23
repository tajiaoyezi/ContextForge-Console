package security

import (
	"path/filepath"
	"strings"
)

// WorkspaceAllowed 校验 workspace root path 是否在白名单（§5.3 / AC5）：
//   - cfg.WorkspaceAllowlist 空（默认）→ allow-all（PRD「单用户本地默认信任本机
//     文件系统」；secure-by-default 不强收敛此处）
//   - 非空 → 严格白名单匹配：rootPath 经 filepath.Clean 规范化后，与每个白名单
//     项（同样 Clean）做完全相等 / prefix 边界对齐 match（防止 `/allowed-evil`
//     被误算入 `/allowed` 白名单）
//
// Windows 注意：filepath.Clean 将正斜杠规范为反斜杠，匹配按系统原生 separator
// 比较；用户在 env CONSOLE_API_WORKSPACE_ALLOWLIST 中提供路径需注意大小写
// （NTFS 通常大小写不敏感，但 Clean 保留原大小写）。
func WorkspaceAllowed(cfg *Config, rootPath string) bool {
	if cfg == nil {
		return false
	}
	if len(cfg.WorkspaceAllowlist) == 0 {
		return true
	}
	target := filepath.Clean(rootPath)
	sep := string(filepath.Separator)
	for _, allowed := range cfg.WorkspaceAllowlist {
		a := filepath.Clean(allowed)
		if target == a {
			return true
		}
		// prefix match：必须在分隔符边界对齐（防止 /a 命中 /abc）
		if strings.HasPrefix(target, a+sep) {
			return true
		}
	}
	return false
}
