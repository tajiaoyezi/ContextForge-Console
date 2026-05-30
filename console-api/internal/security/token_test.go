package security_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// SCEN-2.1.2 / AC2
//
// AC2 (PRD §Constraints 最小认证形态 / Phase 2 验收): 启动时生成 local access
// token；首次启动在终端输出一次性访问链接或 token；未带有效 token 的请求被拒
// （basic auth 作可选配置项；不退回无认证方案）。
//
// 关键断言（拆 2 段 — EnsureToken 持久化 + AuthMiddleware 校验三条路径）：
//   - 首启生成 32 byte base64 + 0600 文件 + stdout 一次性链接 + firstRun=true
//   - 二次启动从文件读 + firstRun=false（token 相同）
//   - AuthMiddleware：白名单跳过 / 无 token 401 / Bearer 正确 200 / Bearer 错 401
//   - AuthMiddleware：?token= query 命中 → set cookie + 302 重定向去 query
//   - subtle.ConstantTimeCompare 防 timing attack（间接：错 token 不打 token 字面到响应）
func init() { gin.SetMode(gin.TestMode) }

func TestEnsureToken(t *testing.T) {
	t.Run("TEST-2.1.2: 首启生成 token + 写 0600 文件 + stdout 一次性链接", func(t *testing.T) {
		clearSecurityEnv(t)
		dir := t.TempDir()
		tokenPath := filepath.Join(dir, "token")
		cfg := &security.Config{
			BindAddr:  "127.0.0.1:8080",
			TokenPath: tokenPath,
		}

		var (
			tok      string
			firstRun bool
			err      error
		)
		stdout := captureStdout(t, func() {
			tok, firstRun, err = security.EnsureToken(cfg)
		})
		if err != nil {
			t.Fatalf("EnsureToken first run err: %v", err)
		}
		if !firstRun {
			t.Fatal("首启应返 firstRun=true，实际 false")
		}
		if len(tok) < 32 {
			t.Fatalf("token 过短（应 >= 32 chars base64），实际 len=%d (%q)", len(tok), tok)
		}
		if !strings.Contains(stdout, tok) {
			t.Fatalf("首启 stdout 应含 token（一次性访问链接），实际 stdout=%q", stdout)
		}
		if !strings.Contains(stdout, "127.0.0.1:8080") {
			t.Fatalf("首启 stdout 应含 BindAddr，实际 stdout=%q", stdout)
		}

		info, statErr := os.Stat(tokenPath)
		if statErr != nil {
			t.Fatalf("TokenPath 文件应存在: %v", statErr)
		}
		// Windows 文件系统不严格遵守 unix mode — 跳过权限断言（Go os.WriteFile 仍传 0600，
		// 但 NTFS ACL 与 unix mode 语义不同）。Linux/macOS 严格校验。
		if runtime.GOOS != "windows" {
			if info.Mode().Perm() != 0o600 {
				t.Fatalf("token 文件权限应为 0600，实际 %o", info.Mode().Perm())
			}
		}
		data, _ := os.ReadFile(tokenPath)
		if strings.TrimSpace(string(data)) != tok {
			t.Fatalf("token 文件内容应等于返回 token，实际文件=%q token=%q", data, tok)
		}
	})

	t.Run("TEST-2.1.2: 二次启动从文件读 token + firstRun=false + stdout 无链接", func(t *testing.T) {
		clearSecurityEnv(t)
		dir := t.TempDir()
		tokenPath := filepath.Join(dir, "token")
		cfg := &security.Config{BindAddr: "127.0.0.1:8080", TokenPath: tokenPath}

		tok1, _, err := security.EnsureToken(cfg)
		if err != nil {
			t.Fatalf("EnsureToken first run err: %v", err)
		}

		var (
			tok2     string
			firstRun bool
		)
		stdout := captureStdout(t, func() {
			tok2, firstRun, err = security.EnsureToken(cfg)
		})
		if err != nil {
			t.Fatalf("EnsureToken second run err: %v", err)
		}
		if firstRun {
			t.Fatal("二次启动应返 firstRun=false，实际 true")
		}
		if tok2 != tok1 {
			t.Fatalf("二次启动 token 应等于首启，实际 first=%q second=%q", tok1, tok2)
		}
		if strings.Contains(stdout, "first-run") || strings.Contains(stdout, tok2) {
			t.Fatalf("二次启动 stdout 不应含一次性链接（token 已持久化），实际 stdout=%q", stdout)
		}
	})
}

func TestAuthMiddleware(t *testing.T) {
	const goodToken = "test-token-abc"
	cfg := &security.Config{}

	newServer := func() *httptest.Server {
		r := gin.New()
		r.Use(security.AuthMiddleware(cfg, goodToken))
		r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
		r.GET("/openapi.json", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"openapi": "3.0"}) })
		r.GET("/api/v1/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		return httptest.NewServer(r)
	}

	t.Run("TEST-2.1.2: 白名单 /healthz /openapi.json 跳过校验", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		for _, p := range []string{"/healthz", "/openapi.json"} {
			resp, err := http.Get(srv.URL + p)
			if err != nil {
				t.Fatalf("GET %s err: %v", p, err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("GET %s 期望 200（白名单），实际 %d", p, resp.StatusCode)
			}
		}
	})

	t.Run("TEST-2.1.2: 无 token /api/v1/* → 401 unauthorized", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		resp, err := http.Get(srv.URL + "/api/v1/x")
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("无 token 期望 401，实际 %d", resp.StatusCode)
		}
		var body map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&body)
		if body["error"] != "unauthorized" {
			t.Fatalf("401 body 期望 {\"error\":\"unauthorized\"}，实际 %v", body)
		}
	})

	t.Run("TEST-2.1.2: Bearer 正确 token → 200", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x", nil)
		req.Header.Set("Authorization", "Bearer "+goodToken)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Bearer 正确 token 期望 200，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.2: Bearer 错 token → 401（不在响应回显 token 字面）", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x", nil)
		req.Header.Set("Authorization", "Bearer wrong-token-xyz")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("Bearer 错 token 期望 401，实际 %d", resp.StatusCode)
		}
		if strings.Contains(string(body), "wrong-token-xyz") || strings.Contains(string(body), goodToken) {
			t.Fatalf("401 响应不应回显任何 token 字面，实际 body=%s", body)
		}
	})

	t.Run("TEST-2.1.2: ?token=正确 → 302 + set cookie + redirect 去 query", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
		}
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x?token="+goodToken+"&keep=1", nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusFound {
			t.Fatalf("?token=正确 期望 302，实际 %d", resp.StatusCode)
		}
		location := resp.Header.Get("Location")
		if strings.Contains(location, "token=") {
			t.Fatalf("302 Location 应去掉 token query，实际 %q", location)
		}
		if !strings.Contains(location, "keep=1") {
			t.Fatalf("302 Location 应保留其他 query 项，实际 %q", location)
		}
		cookies := resp.Cookies()
		var found bool
		for _, ck := range cookies {
			if ck.Name == "console_api_token" && ck.Value == goodToken {
				found = true
			}
		}
		if !found {
			t.Fatalf("应 set cookie console_api_token=%s，实际 cookies=%v", goodToken, cookies)
		}
	})

	t.Run("TEST-2.1.2: ?token=错 → 401", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
		}
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x?token=wrong", nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("?token=错 期望 401，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.2: cookie console_api_token 正确 → 200", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x", nil)
		req.AddCookie(&http.Cookie{Name: "console_api_token", Value: goodToken})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("cookie 正确 期望 200，实际 %d", resp.StatusCode)
		}
	})
}

// TestFirstRunLinkIsAuthHandled (regression, 2026-05-30): the printed first-run
// access link must target an auth-handled path (the /api/v1/* group, where
// AuthMiddleware processes ?token= → Set-Cookie + 302), NOT the bare root "/".
// The router (httpapi.NewRouter) mounts AuthMiddleware only on /api/v1; "/" has no
// handler/middleware, so the advertised http://<addr>/?token=... returned 404 and
// never set the console_api_token cookie (found via live browser testing — the UI
// then 401'd every BFF call). See TestAuthMiddleware "?token=正确" for the cookie
// mechanics this link relies on.
func TestFirstRunLinkIsAuthHandled(t *testing.T) {
	clearSecurityEnv(t)
	dir := t.TempDir()
	cfg := &security.Config{BindAddr: "127.0.0.1:8080", TokenPath: filepath.Join(dir, "token")}
	stdout := captureStdout(t, func() {
		if _, _, err := security.EnsureToken(cfg); err != nil {
			t.Fatalf("EnsureToken err: %v", err)
		}
	})
	if strings.Contains(stdout, "://"+cfg.BindAddr+"/?token=") {
		t.Fatalf("首启链接指向裸根 /?token=（根不在 AuthMiddleware 下 → 404 不设 cookie）: %q", stdout)
	}
	if !strings.Contains(stdout, "/api/v1/") {
		t.Fatalf("首启链接应指向 auth-handled /api/v1/* 路径才能真正设 cookie，实际 stdout=%q", stdout)
	}
}
