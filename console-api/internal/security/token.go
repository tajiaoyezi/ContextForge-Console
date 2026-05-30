package security

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnsureToken 启动时确保 local access token 存在（§5.3 / AC2）：
//   - 首启：crypto/rand 生成 32 字节 → base64 编码 → 写入 TokenPath（权限 0600）
//     → stdout 输出一次性访问链接 → 返 firstRun=true
//   - 二次：从 TokenPath 读已有 token → 返 firstRun=false
//
// TokenPath 解析（优先级）：
//  1. cfg.TokenPath 显式非空（测试 / 用户覆盖）
//  2. $XDG_CONFIG_HOME/contextforge-console/token（XDG 规范）
//  3. os.UserHomeDir()/.contextforge-console/token（fallback，跨平台）
func EnsureToken(cfg *Config) (token string, firstRun bool, err error) {
	if cfg == nil {
		return "", false, fmt.Errorf("EnsureToken: nil cfg")
	}

	path, err := resolveTokenPath(cfg)
	if err != nil {
		return "", false, fmt.Errorf("EnsureToken: resolve TokenPath: %w", err)
	}

	if data, readErr := os.ReadFile(path); readErr == nil {
		t := strings.TrimSpace(string(data))
		if t == "" {
			// n-4 follow-up: 0 byte / 仅空白的 token 文件视为损坏 — stderr 警告 + regenerate
			// 防 "文件存在但内容空" 导致所有请求 401 的隐性退化。
			fmt.Fprintf(os.Stderr,
				"[security] WARNING: TokenPath %q is empty or whitespace-only — regenerating a new token.\n",
				path)
			return generateAndPersist(cfg, path)
		}
		return t, false, nil
	}

	return generateAndPersist(cfg, path)
}

// generateAndPersist 生成 32 字节 random token + base64 编码 + 0600 写文件 +
// stdout 一次性访问链接。
func generateAndPersist(cfg *Config, path string) (string, bool, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", false, fmt.Errorf("crypto/rand: %w", err)
	}
	tok := base64.RawURLEncoding.EncodeToString(raw)

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", false, fmt.Errorf("mkdir TokenPath dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(tok), 0o600); err != nil {
		return "", false, fmt.Errorf("write TokenPath: %w", err)
	}

	// 首启一次性访问链接（AC2）— stdout 唯一输出位（不进 log，AC6）。
	// 必须指向 auth-handled 路径（/api/v1/*，AuthMiddleware 处理 ?token= → Set-Cookie + 302）。
	// 根 "/" 不在 AuthMiddleware 下（httpapi.NewRouter 只把 AuthMiddleware 挂在 /api/v1 group），
	// 照点裸根会 404 且不设 cookie。/api/v1/health/core 是常驻 GET：设完 cookie 后 302 落到
	// 200 健康 JSON，顺带自证 token 生效。
	fmt.Fprintf(os.Stdout,
		"\n[security] Console API first-run access link (open once to set the auth cookie):\n  http://%s/api/v1/health/core?token=%s\n  (token persisted at %s; use Authorization: Bearer <token> on subsequent requests)\n\n",
		cfg.BindAddr, tok, path)

	return tok, true, nil
}

// resolveTokenPath 解析 cfg.TokenPath（优先 cfg / XDG / Home fallback）。
func resolveTokenPath(cfg *Config) (string, error) {
	if cfg.TokenPath != "" {
		return cfg.TokenPath, nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "contextforge-console", "token"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("UserHomeDir: %w", err)
	}
	return filepath.Join(home, ".contextforge-console", "token"), nil
}
