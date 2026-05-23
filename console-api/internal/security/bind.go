// Package security 是 console-api 的安全默认收敛横切层（task-2.1 §3）。
//
// D5（ADR-005 secure-by-default）：默认绑定 127.0.0.1 / 启动生成 local token /
// CORS 默认 deny-all / readonly 可配 / preview 默认关 fail-closed /
// workspace allowlist / 破坏性操作二次确认 / 不外发遥测 / token 不进日志。
//
// 模块拆分（§3 7 模块 + §5.3 8 函数）：
//   - bind.go            : Config struct + LoadConfig（env 加载 + bind 警告）
//   - token.go           : EnsureToken（首启生成 / 后续读 / stdout 一次性链接）
//   - auth_middleware.go : AuthMiddleware（Bearer + ?token= query + cookie + 302）
//   - cors.go            : CORSMiddleware（默认 deny-all / 命中白名单回写 origin）
//   - readonly.go        : ReadonlyMiddleware（POST/PUT/PATCH/DELETE → 403）
//   - preview_toggle.go  : MaybeRedactPreview（shallow copy + fail-closed）
//   - allowlist.go       : WorkspaceAllowed（path/filepath.Clean prefix match）
//   - confirm.go         : ConfirmMiddleware（X-Confirm + ?confirm= 双因子）
package security

// Config 是 console-api 的安全配置（§5.3 task-2.1 struct）。由 LoadConfig() 从
// env 加载，secure-by-default 默认值由 LoadConfig 保证。
type Config struct {
	BindAddr           string   // 默认 "127.0.0.1:8080"；env CONSOLE_API_ADDR
	TokenPath          string   // 默认 $XDG_CONFIG_HOME/contextforge-console/token fallback ~/.contextforge-console/token
	Readonly           bool     // 默认 false；env CONSOLE_API_READONLY=true
	PreviewEnabled     bool     // 默认 false（preview 默认关）；env CONSOLE_API_PREVIEW=true
	CORSOrigins        []string // 默认 []（CORS deny all）；env CONSOLE_API_CORS_ORIGINS（`:` 分隔多值）
	WorkspaceAllowlist []string // workspace root path 白名单；env CONSOLE_API_WORKSPACE_ALLOWLIST（`:` 分隔）
	BasicAuthUser      string   // v1.0 留接口位不实装；空则不启用
	BasicAuthPass      string   // 同上
}

// LoadConfig 从 env 加载安全配置（§5.3 / AC1）：BindAddr 默认 127.0.0.1:8080，
// 非 localhost 绑定时 stderr 警告；其余字段从对应 env 读 + secure-by-default 默认。
//
// RED skeleton: 待 GREEN 阶段实现 env 读取 + secure-by-default 默认 + 警告日志。
func LoadConfig() (*Config, error) {
	panic("security.LoadConfig: not implemented (RED skeleton — see GREEN commit)")
}
