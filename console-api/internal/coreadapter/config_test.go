package coreadapter_test

// task-3.5 (审计 P3) —— LoadConfig 的 CONSOLE_API_MOCK_PROGRESS_INTERVAL 解析单测。
// SCEN-3.5.1 覆盖 AC1（env 未设→0 默认 / 合法 duration→解析 / 非法→留 0 容错）。

import (
	"testing"
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/coreadapter"
)

func TestLoadConfigMockProgressInterval(t *testing.T) {
	// TEST-3.5.1a: env 未设 → 0（default；simulateIndexProgress 回落 2s）
	t.Run("TEST-3.5.1a: env 未设 → MockProgressInterval 0（默认）", func(t *testing.T) {
		cfg, err := coreadapter.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig: %v", err)
		}
		if cfg.MockProgressInterval != 0 {
			t.Errorf("env 未设应为 0，实际 %v", cfg.MockProgressInterval)
		}
	})

	// TEST-3.5.1b: env 设合法 duration → 解析为该值
	t.Run("TEST-3.5.1b: env=500ms → MockProgressInterval 500ms", func(t *testing.T) {
		t.Setenv("CONSOLE_API_MOCK_PROGRESS_INTERVAL", "500ms")
		cfg, err := coreadapter.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig: %v", err)
		}
		if cfg.MockProgressInterval != 500*time.Millisecond {
			t.Errorf("env=500ms 应解析为 500ms，实际 %v", cfg.MockProgressInterval)
		}
	})

	// TEST-3.5.1c: env 非法 → 留 0（容错，不 err 不 panic；与 HTTPTimeout 解析同款）
	t.Run("TEST-3.5.1c: env 非法 → 留 0（容错）", func(t *testing.T) {
		t.Setenv("CONSOLE_API_MOCK_PROGRESS_INTERVAL", "not-a-duration")
		cfg, err := coreadapter.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig 非法 env 不应 err: %v", err)
		}
		if cfg.MockProgressInterval != 0 {
			t.Errorf("非法 env 应留 0，实际 %v", cfg.MockProgressInterval)
		}
	})
}
