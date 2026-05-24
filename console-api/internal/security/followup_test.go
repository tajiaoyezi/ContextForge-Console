package security_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// PR #22 reviewer follow-up tests (2 Minor + 4 Nit) — non-blocking findings,
// 收尾到 chore/task-2.1-followup-nit。
//
// m-1: 注释一致性（无运行时行为，无 test — commit message 标 m-1）
// m-2: AuthMiddleware 空 expected token 纵深防御 → 任何请求 401（不走 ConstantTimeCompare）
// n-1: bind.go env separator Windows 兼容（CORS_ORIGINS / WORKSPACE_ALLOWLIST 支持 ;）
// n-2: cors.go Readonly=true → Allow-Methods 只含 GET/HEAD/OPTIONS
// n-3: cors.go Allow-Headers 含 X-Confirm（task-3.1 cancel endpoint 前置；当前已含，本 test 锁行为）
// n-4: token.go 0 byte token 文件 → stderr 警告 + regenerate

// TEST-2.1.2-followup-m-2 — AuthMiddleware 空 expected token 纵深防御
func TestAuthMiddleware_EmptyExpectedToken(t *testing.T) {
	const emptyExpected = ""
	cfg := &security.Config{}

	newServer := func() *httptest.Server {
		r := gin.New()
		r.Use(security.AuthMiddleware(cfg, emptyExpected))
		r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		r.GET("/api/v1/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		return httptest.NewServer(r)
	}

	t.Run("TEST-2.1.2-followup-m-2: 白名单 /healthz 仍跳过 — 即便 expected 空", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		resp, err := http.Get(srv.URL + "/healthz")
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("白名单期望 200，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.2-followup-m-2: 无任何 token → 401（不走 ConstantTimeCompare 退化）", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		resp, err := http.Get(srv.URL + "/api/v1/x")
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("无 token 期望 401，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.2-followup-m-2: Bearer 空字符串 → 401（防 ConstantTimeCompare(\"\",\"\")==1 退化）", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x", nil)
		req.Header.Set("Authorization", "Bearer ")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("Bearer 空串期望 401，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.2-followup-m-2: ?token= 空 → 401（不应 302 + set cookie）", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse },
		}
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x?token=", nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusFound {
			t.Fatalf("?token= 空期望非 302（不应 set cookie），实际 302 Location=%q", resp.Header.Get("Location"))
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("?token= 空期望 401，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.2-followup-m-2: cookie console_api_token=\"\" → 401", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x", nil)
		req.AddCookie(&http.Cookie{Name: "console_api_token", Value: ""})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("cookie 空串期望 401，实际 %d", resp.StatusCode)
		}
	})
}

// TEST-2.1.3-followup-n-1 — env separator Windows 兼容（; / \n 优先于 :）
func TestLoadConfig_EnvSeparator_Windows(t *testing.T) {
	t.Run("TEST-2.1.3-followup-n-1: CORS_ORIGINS 用 ; 分隔多 origin", func(t *testing.T) {
		clearSecurityEnv(t)
		t.Setenv("CONSOLE_API_CORS_ORIGINS", "https://app.example;https://admin.example")
		cfg, err := security.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig err: %v", err)
		}
		got := strings.Join(cfg.CORSOrigins, "|")
		want := "https://app.example|https://admin.example"
		if got != want {
			t.Fatalf("CORS_ORIGINS ; 分隔期望 %q，实际 %q", want, got)
		}
	})

	t.Run("TEST-2.1.3-followup-n-1: WORKSPACE_ALLOWLIST 用 ; 分隔 Windows 路径含冒号不被误切", func(t *testing.T) {
		clearSecurityEnv(t)
		t.Setenv("CONSOLE_API_WORKSPACE_ALLOWLIST", `C:\workspace1;C:\workspace2`)
		cfg, err := security.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig err: %v", err)
		}
		if len(cfg.WorkspaceAllowlist) != 2 {
			t.Fatalf("Windows 路径 ; 分隔期望 2 项，实际 %d: %v", len(cfg.WorkspaceAllowlist), cfg.WorkspaceAllowlist)
		}
		if cfg.WorkspaceAllowlist[0] != `C:\workspace1` || cfg.WorkspaceAllowlist[1] != `C:\workspace2` {
			t.Fatalf("Windows 路径含冒号不应被误切，实际 %v", cfg.WorkspaceAllowlist)
		}
	})

	t.Run("TEST-2.1.3-followup-n-1: 用 \\n 多行分隔（env 文件多行场景）", func(t *testing.T) {
		clearSecurityEnv(t)
		t.Setenv("CONSOLE_API_CORS_ORIGINS", "https://a.example\nhttps://b.example")
		cfg, err := security.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig err: %v", err)
		}
		if len(cfg.CORSOrigins) != 2 {
			t.Fatalf("\\n 分隔期望 2 项，实际 %d: %v", len(cfg.CORSOrigins), cfg.CORSOrigins)
		}
	})

	t.Run("TEST-2.1.3-followup-n-1: 无 ; / \\n → 单值返单元素（不再按 : 分隔；fix _dispatch/2026-05-24/cf-build-error.md §6.2）", func(t *testing.T) {
		clearSecurityEnv(t)
		// 历史曾按 : fallback 把 "http://a:8080:http://b:9090" 切成 4 段；fix 后单值不再分隔。
		t.Setenv("CONSOLE_API_CORS_ORIGINS", "https://a.example:8080")
		cfg, err := security.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig err: %v", err)
		}
		if len(cfg.CORSOrigins) != 1 || cfg.CORSOrigins[0] != "https://a.example:8080" {
			t.Fatalf("单值期望 [%q]，实际 %v", "https://a.example:8080", cfg.CORSOrigins)
		}
	})
}

// TEST-2.1.3-followup-n-2 — CORS Allow-Methods 与 Readonly 联动
func TestCORSMiddleware_ReadonlyMethods(t *testing.T) {
	t.Run("TEST-2.1.3-followup-n-2: Readonly=true preflight Allow-Methods 不含写方法", func(t *testing.T) {
		cfg := &security.Config{CORSOrigins: []string{"https://app.example"}, Readonly: true}
		r := gin.New()
		r.Use(security.CORSMiddleware(cfg))
		r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		srv := httptest.NewServer(r)
		defer srv.Close()

		req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/x", nil)
		req.Header.Set("Origin", "https://app.example")
		req.Header.Set("Access-Control-Request-Method", "POST")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		methods := resp.Header.Get("Access-Control-Allow-Methods")
		for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
			if strings.Contains(methods, m) {
				t.Fatalf("Readonly=true Allow-Methods 不应含 %s，实际 %q", m, methods)
			}
		}
		for _, m := range []string{"GET", "OPTIONS"} {
			if !strings.Contains(methods, m) {
				t.Fatalf("Readonly=true Allow-Methods 应含 %s，实际 %q", m, methods)
			}
		}
	})

	t.Run("TEST-2.1.3-followup-n-2: Readonly=false preflight Allow-Methods 含全套（回归保护）", func(t *testing.T) {
		cfg := &security.Config{CORSOrigins: []string{"https://app.example"}, Readonly: false}
		r := gin.New()
		r.Use(security.CORSMiddleware(cfg))
		r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		srv := httptest.NewServer(r)
		defer srv.Close()

		req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/x", nil)
		req.Header.Set("Origin", "https://app.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		methods := resp.Header.Get("Access-Control-Allow-Methods")
		for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"} {
			if !strings.Contains(methods, m) {
				t.Fatalf("Readonly=false Allow-Methods 应含 %s，实际 %q", m, methods)
			}
		}
	})
}

// TEST-2.1.3-followup-n-3 — Allow-Headers 含 X-Confirm（task-3.1 cancel 前置）
func TestCORSMiddleware_AllowHeadersIncludesXConfirm(t *testing.T) {
	t.Run("TEST-2.1.3-followup-n-3: preflight response Allow-Headers 含 Authorization + X-Confirm", func(t *testing.T) {
		cfg := &security.Config{CORSOrigins: []string{"https://app.example"}}
		r := gin.New()
		r.Use(security.CORSMiddleware(cfg))
		r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		srv := httptest.NewServer(r)
		defer srv.Close()

		req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/x", nil)
		req.Header.Set("Origin", "https://app.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		headers := resp.Header.Get("Access-Control-Allow-Headers")
		for _, h := range []string{"Authorization", "X-Confirm"} {
			if !strings.Contains(headers, h) {
				t.Fatalf("Allow-Headers 应含 %s，实际 %q", h, headers)
			}
		}
	})
}

// TEST-2.1.2-followup-n-4 — 0 byte token 文件 → stderr 警告 + regenerate
func TestEnsureToken_EmptyFile(t *testing.T) {
	t.Run("TEST-2.1.2-followup-n-4: 0 byte token 文件 → stderr 警告 + regenerate + 写回非空", func(t *testing.T) {
		clearSecurityEnv(t)
		dir := t.TempDir()
		tokenPath := filepath.Join(dir, "token")
		if err := os.WriteFile(tokenPath, []byte{}, 0o600); err != nil {
			t.Fatalf("pre-create empty file: %v", err)
		}

		cfg := &security.Config{BindAddr: "127.0.0.1:8080", TokenPath: tokenPath}
		var (
			tok      string
			firstRun bool
			err      error
		)
		stderr := captureStderr(t, func() {
			_ = captureStdout(t, func() {
				tok, firstRun, err = security.EnsureToken(cfg)
			})
		})
		if err != nil {
			t.Fatalf("EnsureToken err: %v", err)
		}
		if tok == "" {
			t.Fatal("0 byte 文件应触发 regenerate，token 应非空")
		}
		if !firstRun {
			t.Fatal("0 byte 文件 regenerate 应返 firstRun=true（视同首启）")
		}
		if !strings.Contains(strings.ToLower(stderr), "warning") &&
			!strings.Contains(strings.ToLower(stderr), "empty") {
			t.Fatalf("0 byte 文件应 stderr 警告（warning/empty 字面），实际 stderr=%q", stderr)
		}

		// 文件已 regenerate
		data, _ := os.ReadFile(tokenPath)
		if strings.TrimSpace(string(data)) != tok {
			t.Fatalf("文件应写回新 token，实际 %q != %q", strings.TrimSpace(string(data)), tok)
		}
	})

	t.Run("TEST-2.1.2-followup-n-4: 仅含空白字符的 token 文件 → 同 0 byte 处理", func(t *testing.T) {
		clearSecurityEnv(t)
		dir := t.TempDir()
		tokenPath := filepath.Join(dir, "token")
		if err := os.WriteFile(tokenPath, []byte("   \n\t  \n"), 0o600); err != nil {
			t.Fatalf("pre-create whitespace file: %v", err)
		}
		cfg := &security.Config{BindAddr: "127.0.0.1:8080", TokenPath: tokenPath}
		var (
			tok      string
			firstRun bool
			err      error
		)
		stderr := captureStderr(t, func() {
			_ = captureStdout(t, func() {
				tok, firstRun, err = security.EnsureToken(cfg)
			})
		})
		if err != nil {
			t.Fatalf("EnsureToken err: %v", err)
		}
		if tok == "" {
			t.Fatal("空白 token 应触发 regenerate，token 应非空")
		}
		if !firstRun {
			t.Fatal("空白 token regenerate 应返 firstRun=true")
		}
		if !strings.Contains(strings.ToLower(stderr), "warning") &&
			!strings.Contains(strings.ToLower(stderr), "empty") {
			t.Fatalf("空白 token 应 stderr 警告，实际 stderr=%q", stderr)
		}
	})
}
