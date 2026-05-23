package security_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/security"
)

// SCEN-2.1.3 / AC3
//
// AC3 (PRD §Constraints 安全 / Phase 2 验收): CORS 默认收敛；read-only mode
// 可配置（开启时拦截写/破坏性操作）。
//
// 关键断言（拆 2 段 — CORSMiddleware + ReadonlyMiddleware）：
//   - CORS 默认 cfg.CORSOrigins 空 → 不写 Access-Control-Allow-Origin
//   - CORS 命中白名单 → 回写**该 origin**（非通配 *）
//   - CORS 未命中白名单 → 不写
//   - Readonly=true + POST/PUT/PATCH/DELETE → 403 readonly mode
//   - Readonly=true + GET/HEAD → 放行
//   - Readonly=false → 全放行
func TestCORSMiddleware(t *testing.T) {
	t.Run("TEST-2.1.3: 默认 cfg.CORSOrigins 空 → 不写 Access-Control-Allow-Origin", func(t *testing.T) {
		r := gin.New()
		r.Use(security.CORSMiddleware(&security.Config{}))
		r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		srv := httptest.NewServer(r)
		defer srv.Close()

		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
		req.Header.Set("Origin", "https://evil.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("默认 deny-all 期望无 Access-Control-Allow-Origin，实际 %q", got)
		}
	})

	t.Run("TEST-2.1.3: env 白名单命中 → 回写该 origin（非通配 *）", func(t *testing.T) {
		cfg := &security.Config{CORSOrigins: []string{"https://app.example", "https://admin.example"}}
		r := gin.New()
		r.Use(security.CORSMiddleware(cfg))
		r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		srv := httptest.NewServer(r)
		defer srv.Close()

		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
		req.Header.Set("Origin", "https://app.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		got := resp.Header.Get("Access-Control-Allow-Origin")
		if got != "https://app.example" {
			t.Fatalf("命中白名单期望回写 https://app.example，实际 %q", got)
		}
		if got == "*" {
			t.Fatalf("不应回写通配 *，实际 %q", got)
		}
	})

	t.Run("TEST-2.1.3: env 白名单未命中 → 不写 Access-Control-Allow-Origin", func(t *testing.T) {
		cfg := &security.Config{CORSOrigins: []string{"https://app.example"}}
		r := gin.New()
		r.Use(security.CORSMiddleware(cfg))
		r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		srv := httptest.NewServer(r)
		defer srv.Close()

		req, _ := http.NewRequest(http.MethodGet, srv.URL+"/x", nil)
		req.Header.Set("Origin", "https://evil.example")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		defer resp.Body.Close()
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("未命中白名单期望无 Access-Control-Allow-Origin，实际 %q", got)
		}
	})
}

func TestReadonlyMiddleware(t *testing.T) {
	newServer := func(readonly bool) *httptest.Server {
		r := gin.New()
		r.Use(security.ReadonlyMiddleware(&security.Config{Readonly: readonly}))
		r.GET("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		r.POST("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		r.PUT("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		r.PATCH("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		r.DELETE("/x", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
		return httptest.NewServer(r)
	}

	t.Run("TEST-2.1.3: Readonly=true + POST/PUT/PATCH/DELETE → 403 readonly mode", func(t *testing.T) {
		srv := newServer(true)
		defer srv.Close()
		for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			req, _ := http.NewRequest(m, srv.URL+"/x", nil)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("%s err: %v", m, err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusForbidden {
				t.Fatalf("Readonly=true %s 期望 403，实际 %d", m, resp.StatusCode)
			}
		}
	})

	t.Run("TEST-2.1.3: Readonly=true + GET → 放行 200", func(t *testing.T) {
		srv := newServer(true)
		defer srv.Close()
		resp, err := http.Get(srv.URL + "/x")
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Readonly=true GET 期望 200，实际 %d", resp.StatusCode)
		}
	})

	t.Run("TEST-2.1.3: Readonly=false + POST → 放行 200", func(t *testing.T) {
		srv := newServer(false)
		defer srv.Close()
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/x", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("err: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Readonly=false POST 期望 200，实际 %d", resp.StatusCode)
		}
	})
}
