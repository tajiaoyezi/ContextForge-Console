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

		// Assert that the initial tables all contain "schema_version"
		assert.Contains(t, sqlContent, "console_meta")
		assert.Contains(t, sqlContent, "workspaces")
		assert.Contains(t, sqlContent, "index_jobs")
		assert.Contains(t, sqlContent, "memory_operations")
		assert.Contains(t, sqlContent, "eval_runs")
		assert.Contains(t, sqlContent, "schema_version")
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
