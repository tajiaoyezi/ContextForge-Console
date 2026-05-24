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

import (
	"fmt"
	"os"
	"strings"
)

// Config 是 console-api 的安全配置（§5.3 task-2.1 struct）。由 LoadConfig() 从
// env 加载，secure-by-default 默认值由 LoadConfig 保证。
type Config struct {
	BindAddr           string   // 默认 "127.0.0.1:8080"；env CONSOLE_API_ADDR
	TokenPath          string   // 默认 $XDG_CONFIG_HOME/contextforge-console/token fallback ~/.contextforge-console/token
	Readonly           bool     // 默认 false；env CONSOLE_API_READONLY=true
	PreviewEnabled     bool     // 默认 false（preview 默认关）；env CONSOLE_API_PREVIEW=true
	CORSOrigins        []string // 默认 []（CORS deny all）；env CONSOLE_API_CORS_ORIGINS（`;` 或 `\n` 分隔多值；无则退化 `:`）
	WorkspaceAllowlist []string // workspace root path 白名单；env CONSOLE_API_WORKSPACE_ALLOWLIST（`;` 或 `\n` 分隔；无则退化 `:`）
	BasicAuthUser      string   // v1.0 留接口位不实装；空则不启用
	BasicAuthPass      string   // 同上
}

const (
	envBindAddr           = "CONSOLE_API_ADDR"
	envTokenPath          = "CONSOLE_API_TOKEN_PATH"
	envReadonly           = "CONSOLE_API_READONLY"
	envPreview            = "CONSOLE_API_PREVIEW"
	envCORSOrigins        = "CONSOLE_API_CORS_ORIGINS"
	envWorkspaceAllowlist = "CONSOLE_API_WORKSPACE_ALLOWLIST"
	envBasicAuthUser      = "CONSOLE_API_BASIC_AUTH_USER"
	envBasicAuthPass      = "CONSOLE_API_BASIC_AUTH_PASS"

	defaultBindAddr = "127.0.0.1:8080"
)

// LoadConfig 从 env 加载安全配置，带 secure-by-default 默认（§5.3 / AC1）：
//   - BindAddr 默认 127.0.0.1:8080；非 localhost 绑定时 stderr 警告
//   - Readonly 默认 false
//   - PreviewEnabled 默认 false（preview 默认关 — fail-closed）
//   - CORSOrigins 默认 nil（deny-all）
//   - WorkspaceAllowlist 默认 nil（allow-all，单用户本地默认信任本机 FS）
//
// TokenPath 默认空（由 token.go::resolveTokenPath 走 XDG/Home fallback 解析）；
// 测试时可通过 env CONSOLE_API_TOKEN_PATH 覆盖以隔离 HOME。
func LoadConfig() (*Config, error) {
	cfg := &Config{
		BindAddr:           getenvDefault(envBindAddr, defaultBindAddr),
		TokenPath:          os.Getenv(envTokenPath),
		Readonly:           parseBoolEnv(envReadonly),
		PreviewEnabled:     parseBoolEnv(envPreview),
		CORSOrigins:        splitListEnv(os.Getenv(envCORSOrigins)),
		WorkspaceAllowlist: splitListEnv(os.Getenv(envWorkspaceAllowlist)),
		BasicAuthUser:      os.Getenv(envBasicAuthUser),
		BasicAuthPass:      os.Getenv(envBasicAuthPass),
	}

	if !isLocalhostBind(cfg.BindAddr) {
		fmt.Fprintf(os.Stderr,
			"[security] WARNING: %s=%q is not a localhost bind — secure-by-default expects 127.0.0.1 / localhost binding (ADR-005 D5).\n",
			envBindAddr, cfg.BindAddr)
	}

	return cfg, nil
}

// isLocalhostBind 报告 addr 是否绑定本地回环（127.0.0.1 / [::1] / localhost）。
// 空 host（如 ":8080" 按 Go 惯例绑所有接口）视为风险绑定 — 触发警告。
func isLocalhostBind(addr string) bool {
	host := addr
	if i := strings.LastIndex(addr, ":"); i >= 0 {
		if strings.HasPrefix(addr, "[") {
			if j := strings.Index(addr, "]"); j > 0 {
				host = addr[1:j]
			}
		} else {
			host = addr[:i]
		}
	}
	switch host {
	case "127.0.0.1", "::1", "localhost":
		return true
	}
	return false
}

func getenvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseBoolEnv(key string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return v == "true" || v == "1" || v == "yes" || v == "on"
}

// splitListEnv 按 ';' / '\n' 分隔 env 字符串。
//
// 单值（含 0 个 ';' 且 0 个 '\n'）→ 返单元素 []string{trim(s)}。
// 历史曾按 ':' 兜底分隔（Unix PATH 风格），切 ContextForge http 模式时发现
// 把 "http://localhost:3000" 误分成 ["http", "//localhost", "3000"] →
// CORS middleware origin 永不匹配 → 跨源全 401（_dispatch/2026-05-24/cf-build-error.md §6.2）。
// 同样问题影响 Windows 路径 "C:\workspace"。
//
// 多值用 ';' 推荐（含 URL / Windows 路径均安全）；'\n' 兼容 .env 多行场景；
// 空串返 nil（n-1 follow-up）。
func splitListEnv(s string) []string {
	if s == "" {
		return nil
	}
	var parts []string
	switch {
	case strings.ContainsRune(s, ';'):
		parts = strings.Split(s, ";")
	case strings.ContainsRune(s, '\n'):
		parts = strings.Split(s, "\n")
	default:
		// fix: 单值不再按 ':' fallback（防 URL / Windows 路径误分）
		parts = []string{s}
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
