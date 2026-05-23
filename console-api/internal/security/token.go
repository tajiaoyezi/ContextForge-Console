package security

// EnsureToken 启动时确保 local access token 存在（§5.3 / AC2）：
//   - 首启：crypto/rand 32 byte → base64 编码 → 写 TokenPath（0600）→ stdout
//     一次性访问链接 → 返 firstRun=true
//   - 二次：从 TokenPath 读已有 token → 返 firstRun=false
//
// TokenPath 解析：cfg.TokenPath 非空优先；否则 $XDG_CONFIG_HOME/contextforge-console/token
// fallback $HOME/.contextforge-console/token（os.UserHomeDir 跨平台）。
//
// RED skeleton: 待 GREEN 阶段实现 crypto/rand 生成 + 0600 持久化 + 首启链接 +
// XDG/Home fallback TokenPath 解析。
func EnsureToken(cfg *Config) (token string, firstRun bool, err error) {
	panic("security.EnsureToken: not implemented (RED skeleton — see GREEN commit)")
}
