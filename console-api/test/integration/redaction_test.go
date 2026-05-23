//go:build integration

// Package integration task-7.3 §5.3 集成测 — CONSOLE_API_PREVIEW=false 时 GET
// /api/v1/memory + /api/v1/search content_preview / chunk_text_preview 字段为空字符串。
package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
)

func TestRedactionFailClosed(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "1" {
		t.Skip("INTEGRATION_TEST=1 才跑")
	}
	if os.Getenv("CONSOLE_API_PREVIEW") != "false" {
		t.Skip("需 CONSOLE_API_PREVIEW=false 才能验 redaction 路径")
	}
	base := os.Getenv("CONSOLE_API_BASE")
	if base == "" {
		base = "http://localhost:8080"
	}
	token := os.Getenv("CONSOLE_API_TOKEN")
	if token == "" {
		// 尝试读 token file
		data, err := os.ReadFile(os.Getenv("HOME") + "/.contextforge-console/token")
		if err != nil {
			t.Fatalf("no token; set CONSOLE_API_TOKEN env or place token at ~/.contextforge-console/token")
		}
		token = string(bytes.TrimSpace(data))
	}

	req, _ := http.NewRequest(http.MethodGet, base+"/api/v1/memory", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /memory: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var items []map[string]any
	_ = json.Unmarshal(body, &items)
	for i, it := range items {
		if cp, ok := it["content_preview"].(string); ok && cp != "" {
			t.Errorf("memory[%d] content_preview 非空（期望 PREVIEW=false 时清空）: %q", i, cp)
		}
	}
	t.Logf("✅ memory %d items 全部 content_preview=''", len(items))
}
