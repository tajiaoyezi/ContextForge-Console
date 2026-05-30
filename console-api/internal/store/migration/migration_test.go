package migration

import (
	"context"
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

//go:embed migrations/*.sql
var testMigrationsFS embed.FS

func TestMigrationSkeletal(t *testing.T) {
	t.Run("TEST-1.4.1: Up, Down, and Version stub behavior", func(t *testing.T) {
		ctx := context.Background()

		// Test with nil DB
		err := Up(ctx, nil, testMigrationsFS)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database connection is nil")

		err = Down(ctx, nil, testMigrationsFS, 1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database connection is nil")

		_, _, err = Version(ctx, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database connection is nil")
	})

	t.Run("TEST-1.4.4: Metadata PostgreSQL schema embeds initial files and contains schema_version", func(t *testing.T) {
		// Read 0001_init.up.sql from embedded FS
		data, err := testMigrationsFS.ReadFile("migrations/0001_init.up.sql")
		assert.NoError(t, err)
		sqlContent := string(data)

		// task-1.6: 0001 仅建 console_meta + workspaces 基础表（schema_version 脚手架）。
		// 原断言 index_jobs/memory_operations/eval_runs 三占位表已删 —— 那些占位表是
		// 0004 collision bug 源（被各域真实表 jobs/memory_ops/eval_runs 取代），由 task-1.6
		// 从 0001 移除；负向断言见 TEST-1.6.1。
		assert.Contains(t, sqlContent, "console_meta")
		assert.Contains(t, sqlContent, "workspaces")
		assert.Contains(t, sqlContent, "schema_version")
	})

	t.Run("TEST-1.6.1: 0001_init 不再建 index_jobs/memory_operations/eval_runs 死占位表", func(t *testing.T) {
		data, err := testMigrationsFS.ReadFile("migrations/0001_init.up.sql")
		assert.NoError(t, err)
		sqlContent := string(data)

		// 这 3 张占位表被 0002 jobs / 0003 memory_ops / 0004 eval_runs（真实 schema）取代；
		// 留在 0001 会致 0004 eval_runs 同名 collision（CREATE IF NOT EXISTS no-op → CREATE
		// INDEX(started_at) 缺列失败）。AC1：0001 不得再 CREATE 它们。
		// 断言 CREATE 语句（非裸表名）—— 解释性注释里会提及表名，断 CREATE 语句才精确。
		assert.NotContains(t, sqlContent, "TABLE IF NOT EXISTS index_jobs")
		assert.NotContains(t, sqlContent, "TABLE IF NOT EXISTS memory_operations")
		assert.NotContains(t, sqlContent, "TABLE IF NOT EXISTS eval_runs")
		// console_meta / workspaces 保留
		assert.Contains(t, sqlContent, "TABLE IF NOT EXISTS console_meta")
		assert.Contains(t, sqlContent, "TABLE IF NOT EXISTS workspaces")
	})

	t.Run("TEST-1.4.5: store package does not import Core internal packages (D1 boundary protection)", func(t *testing.T) {
		// Static check: verify that internal/store does not import any external or core-related packages
		forbiddenPrefix := "github.com/tajiaoyezi/" + "ContextForge-Console/core"

		// Walk through D:\CodeWorkspace\code\ContextForge-Console-wt-task-1.4\console-api\internal\store
		storeDir := ".."
		err := filepath.Walk(storeDir, func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && strings.HasSuffix(info.Name(), ".go") {
				// We can read file content and check import lines
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				content := string(data)
				assert.NotContains(t, content, `"`+forbiddenPrefix)
			}
			return nil
		})
		assert.NoError(t, err)
	})
}
