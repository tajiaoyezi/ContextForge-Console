package store_test

// task-6.2 (ADR-003 D3) —— SelectEvalRunsStore 选择逻辑单测（CI 可跑，无需 PG）。
// SCEN-6.2.2 覆盖 AC3（默认 InMemory）/ AC4（pg 不可达 fail-fast）。

import (
	"context"
	"testing"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

func TestSelectEvalRunsStore(t *testing.T) {
	// SCEN-6.2.2 / AC3
	t.Run("TEST-6.2.3: backend 空 → InMemoryEvalRunsStore（默认，不碰 DB）", func(t *testing.T) {
		s, cleanup, err := store.SelectEvalRunsStore(context.Background(), "", "")
		if err != nil {
			t.Fatalf("默认分支不应 err: %v", err)
		}
		if cleanup == nil {
			t.Fatal("cleanup 不应 nil（应为 no-op func）")
		}
		defer cleanup()
		if _, ok := s.(*store.InMemoryEvalRunsStore); !ok {
			t.Fatalf("期望 *InMemoryEvalRunsStore，实际 %T", s)
		}
	})

	// SCEN-6.2.2 / AC3：未知值也回落默认 InMemory
	t.Run("TEST-6.2.3b: backend 未知值 → 仍 InMemoryEvalRunsStore", func(t *testing.T) {
		s, cleanup, err := store.SelectEvalRunsStore(context.Background(), "sqlite", "")
		if err != nil {
			t.Fatalf("未知 backend 不应 err: %v", err)
		}
		defer cleanup()
		if _, ok := s.(*store.InMemoryEvalRunsStore); !ok {
			t.Fatalf("期望 *InMemoryEvalRunsStore，实际 %T", s)
		}
	})

	// SCEN-6.2.2 / AC4
	t.Run("TEST-6.2.4: backend=pg + 不可达 DSN → error（fail-fast，不回退 InMemory）", func(t *testing.T) {
		s, cleanup, err := store.SelectEvalRunsStore(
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
