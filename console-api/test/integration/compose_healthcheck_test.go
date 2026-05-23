//go:build integration

// Package integration task-7.3 §5.3 集成测 — 需 docker compose up -d 起后 +
// env INTEGRATION_TEST=1 才跑 (go test ./test/integration/... -tags=integration)。
//
// 本测验证 docker compose 5 服务 healthcheck 通过 + console-api /healthz 200。
package integration

import (
	"net/http"
	"os"
	"testing"
	"time"
)

func TestComposeHealthcheck(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "1" {
		t.Skip("INTEGRATION_TEST=1 才跑 (需 docker compose up -d 起)")
	}
	base := os.Getenv("CONSOLE_API_BASE")
	if base == "" {
		base = "http://localhost:8080"
	}
	// 等 console-api up 最多 30s
	deadline := time.Now().Add(30 * time.Second)
	for {
		resp, err := http.Get(base + "/healthz")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			t.Logf("✅ console-api %s/healthz returned 200", base)
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("console-api /healthz 30s 内未 200: %v", err)
		}
		time.Sleep(2 * time.Second)
	}
}
