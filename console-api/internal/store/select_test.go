package store_test

// task-3.4 (issue #41) —— store backend 选择逻辑单测（CI 可跑，无需 PG）。
// SCEN-3.4.2 覆盖 AC3（默认 InMemory）/ AC4（pg 不可达 fail-fast）。

import (
	"context"
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

func TestSelectJobsStore(t *testing.T) {
	// SCEN-3.4.2 / AC3
	t.Run("TEST-3.4.3: backend 空 → InMemoryJobsStore（默认，不碰 DB）", func(t *testing.T) {
		s, cleanup, err := store.SelectJobsStore(context.Background(), "", "")
		if err != nil {
			t.Fatalf("默认分支不应 err: %v", err)
		}
		if cleanup == nil {
			t.Fatal("cleanup 不应 nil（应为 no-op func）")
		}
		defer cleanup()
		if _, ok := s.(*store.InMemoryJobsStore); !ok {
			t.Fatalf("期望 *InMemoryJobsStore，实际 %T", s)
		}
	})

	// SCEN-3.4.2 / AC3：未知值也回落默认 InMemory
	t.Run("TEST-3.4.3b: backend 未知值 → 仍 InMemoryJobsStore", func(t *testing.T) {
		s, cleanup, err := store.SelectJobsStore(context.Background(), "sqlite", "")
		if err != nil {
			t.Fatalf("未知 backend 不应 err: %v", err)
		}
		defer cleanup()
		if _, ok := s.(*store.InMemoryJobsStore); !ok {
			t.Fatalf("期望 *InMemoryJobsStore，实际 %T", s)
		}
	})

	// SCEN-3.4.2 / AC4
	t.Run("TEST-3.4.4: backend=pg + 不可达 DSN → error（fail-fast，不回退 InMemory）", func(t *testing.T) {
		s, cleanup, err := store.SelectJobsStore(
			context.Background(), "pg",
			"postgres://u:p@127.0.0.1:1/db?sslmode=disable&connect_timeout=1",
		)
		if err == nil {
			if cleanup != nil {
				cleanup()
			}
			t.Fatal("pg + 不可达 DSN 应返 error（fail-fast）")
		}
		if s != nil {
			t.Errorf("失败时 store 应为 nil，实际 %T", s)
		}
	})
}
