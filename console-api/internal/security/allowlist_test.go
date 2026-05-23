package security_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// SCEN-2.1.5 / AC5
//
// AC5 (PRD §Constraints 安全): workspace allowlist 生效；删除 memory / 取消任务
// / 改配置等破坏性操作需二次确认。
//
// 关键断言（拆 2 段 — WorkspaceAllowed + ConfirmMiddleware）：
//   - WorkspaceAllowed 空白名单 → allow-all
//   - 非空 → prefix match + 完全相等都命中
//   - 边界对齐：/a 不命中 /abc（防 /allowed-evil 被算入 /allowed 白名单）
//   - ConfirmMiddleware 缺 X-Confirm header → 412
//   - 缺 ?confirm=true query → 412
//   - 双因子全有 → 放行
func TestWorkspaceAllowed(t *testing.T) {
	t.Run("TEST-2.1.5: 空白名单 → allow-all", func(t *testing.T) {
		cfg := &security.Config{WorkspaceAllowlist: nil}
		if !security.WorkspaceAllowed(cfg, "/any/path") {
			t.Fatal("空白名单应 allow-all")
		}
		if !security.WorkspaceAllowed(cfg, "") {
			t.Fatal("空白名单应 allow-all 包括空 path")
		}
	})

	t.Run("TEST-2.1.5: 非空白名单 完全相等 → 命中", func(t *testing.T) {
		cfg := &security.Config{WorkspaceAllowlist: []string{filepath.FromSlash("/allowed")}}
		if !security.WorkspaceAllowed(cfg, filepath.FromSlash("/allowed")) {
			t.Fatal("完全相等应命中")
		}
	})

	t.Run("TEST-2.1.5: prefix match 在分隔符边界命中", func(t *testing.T) {
		cfg := &security.Config{WorkspaceAllowlist: []string{filepath.FromSlash("/allowed")}}
		if !security.WorkspaceAllowed(cfg, filepath.FromSlash("/allowed/sub/dir")) {
			t.Fatal("/allowed/sub 应命中前缀 /allowed")
		}
	})

	t.Run("TEST-2.1.5: 边界对齐 /a 不命中 /abc 防止白名单泄漏", func(t *testing.T) {
		cfg := &security.Config{WorkspaceAllowlist: []string{filepath.FromSlash("/allowed")}}
		if security.WorkspaceAllowed(cfg, filepath.FromSlash("/allowed-evil")) {
			t.Fatal("/allowed-evil 不应命中 /allowed 白名单（边界对齐）")
		}
		if security.WorkspaceAllowed(cfg, filepath.FromSlash("/allowedevil")) {
			t.Fatal("/allowedevil 不应命中")
		}
	})

	t.Run("TEST-2.1.5: 多白名单项 任一命中即放行", func(t *testing.T) {
		cfg := &security.Config{WorkspaceAllowlist: []string{
			filepath.FromSlash("/home/a"),
			filepath.FromSlash("/home/b"),
		}}
		if !security.WorkspaceAllowed(cfg, filepath.FromSlash("/home/b/x")) {
			t.Fatal("/home/b/x 应命中 /home/b")
		}
		if security.WorkspaceAllowed(cfg, filepath.FromSlash("/home/c")) {
			t.Fatal("/home/c 不应命中任何白名单")
		}
	})
}

func TestConfirmMiddleware(t *testing.T) {
	newServer := func() *httptest.Server {
		r := gin.New()
		r.Use(security.ConfirmMiddleware(&security.Config{}))
		r.DELETE("/api/v1/dangerous", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"deleted": true}) })
		return httptest.NewServer(r)
	}

	t.Run("TEST-2.1.5: 缺 X-Confirm header → 412 confirmation required", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/dangerous?confirm=true", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusPreconditionFailed {
			t.Fatalf("缺 header 期望 412，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.5: 缺 ?confirm=true query → 412", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/dangerous", nil)
		req.Header.Set("X-Confirm", "yes")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusPreconditionFailed {
			t.Fatalf("缺 query 期望 412，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.5: 双因子全有 → 放行 200", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/dangerous?confirm=true", nil)
		req.Header.Set("X-Confirm", "yes")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("双因子全有期望 200，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.5: 双因子值错 → 412（X-Confirm 必须严格 yes，confirm 必须严格 true）", func(t *testing.T) {
		srv := newServer()
		defer srv.Close()
		// X-Confirm: maybe（非 yes）
		req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/api/v1/dangerous?confirm=true", nil)
		req.Header.Set("X-Confirm", "maybe")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusPreconditionFailed {
			t.Fatalf("X-Confirm=maybe 期望 412，实际 %d", resp.StatusCode)
		}
	})
}
