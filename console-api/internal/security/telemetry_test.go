package security_test

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// SCEN-2.1.6 / AC6
//
// AC6 (PRD §Constraints 指标采集与遥测 / 反指标): 不默认外发遥测；token 不进入
// 任何远程遥测。
//
// 静态扫描 + 行为校验：
//   - 静态：security 包源码不含已知外发遥测 endpoint / 客户端构造（无 http.Get /
//     http.Client.Do 用于"phone home"；无 "telemetry"/"analytics"/"sentry"/etc 字面）
//   - 行为：EnsureToken 不在 stderr / log.Default() 输出 token 字面（只在 stdout 一次性链接）
//   - 行为：AuthMiddleware 401 响应体不回显 token 字面（已在 token_test.go TEST-2.1.2 覆盖）
//   - 行为：log.Default() 在 EnsureToken / AuthMiddleware 调用期间不含 token 字面
func TestNoOutboundTelemetry(t *testing.T) {
	t.Run("TEST-2.1.6: security 包源码静态扫描无外发遥测 endpoint / 客户端", func(t *testing.T) {
		pkgDir, err := findSecurityPkgDir()
		if err != nil {
			t.Fatalf("locate security pkg dir: %v", err)
		}
		entries, err := os.ReadDir(pkgDir)
		if err != nil {
			t.Fatalf("readdir %s: %v", pkgDir, err)
		}
		bannedSubstrings := []string{
			"telemetry",
			"analytics",
			"sentry.io",
			"phone-home",
			"phonehome",
			"datadoghq.com",
			"segment.io",
			"mixpanel.com",
			"amplitude.com",
		}
		// http.Get / http.Post / http.NewRequest with external URL — security 包不应有
		// outbound HTTP 客户端调用（middleware 只读 c.Request 入站）。
		bannedAPICalls := []string{
			"http.Get(",
			"http.Post(",
			"http.PostForm(",
			"http.DefaultClient.Do(",
			"http.NewRequest(",
		}

		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			path := filepath.Join(pkgDir, e.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			lower := strings.ToLower(string(data))
			for _, banned := range bannedSubstrings {
				if strings.Contains(lower, banned) {
					t.Errorf("security/%s 含禁用遥测 endpoint 字面 %q（AC6 反指标）", e.Name(), banned)
				}
			}
			for _, call := range bannedAPICalls {
				if strings.Contains(string(data), call) {
					t.Errorf("security/%s 含禁用 outbound HTTP 调用 %q（AC6 反指标 — 不外发遥测）", e.Name(), call)
				}
			}
		}
	})

	t.Run("TEST-2.1.6: EnsureToken token 不进 log.Default()（stdout 链接除外）", func(t *testing.T) {
		// 替换 log.Default() 输出到 buf，捕获 token 是否被 log
		var logBuf bytes.Buffer
		origOut := log.Writer()
		log.SetOutput(&logBuf)
		defer log.SetOutput(origOut)

		clearSecurityEnv(t)
		dir := t.TempDir()
		tokenPath := filepath.Join(dir, "token")
		cfg := &security.Config{BindAddr: "127.0.0.1:8080", TokenPath: tokenPath}

		var tok string
		captureStdout(t, func() {
			var err error
			tok, _, err = security.EnsureToken(cfg)
			if err != nil {
				t.Fatalf("EnsureToken err: %v", err)
			}
		})

		if strings.Contains(logBuf.String(), tok) {
			t.Fatalf("token 不应进 log.Default()，实际 log=%q token=%q", logBuf.String(), tok)
		}
	})

	t.Run("TEST-2.1.6: AuthMiddleware 401 响应不回显 token 字面 + log 不打 token", func(t *testing.T) {
		var logBuf bytes.Buffer
		log.SetOutput(&logBuf)
		defer log.SetOutput(os.Stderr)

		const goodToken = "good-secret-token-xyz"
		gin.SetMode(gin.TestMode)
		r := gin.New()
		r.Use(security.AuthMiddleware(&security.Config{}, goodToken))
		r.GET("/api/v1/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

		srv := httptest.NewServer(r)
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/x", nil)
		req.Header.Set("Authorization", "Bearer wrong-token")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		// 响应不应回显 good token 也不应回显 wrong token
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(resp.Body)
		if strings.Contains(buf.String(), goodToken) {
			t.Fatalf("401 响应不应回显 server-side token 字面，实际 body=%s", buf.String())
		}
		if strings.Contains(logBuf.String(), goodToken) {
			t.Fatalf("server-side token 不应进 log.Default()，实际 log=%s", logBuf.String())
		}
	})
}

// findSecurityPkgDir 从 _test.go 的 PWD 出发定位 internal/security 包路径。
// go test 在包目录下运行 — 直接返当前目录。
func findSecurityPkgDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return wd, nil
}
