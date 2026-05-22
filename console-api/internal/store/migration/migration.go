package migration

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// getMigrateInstance helper to create the migrate instance
func getMigrateInstance(db *sql.DB, sources fs.FS) (*migrate.Migrate, error) {
	if db == nil {
		return nil, errors.New("database connection is nil")
	}
	if sources == nil {
		return nil, errors.New("migration sources FS is nil")
	}

	// Try "migrations" subdirectory first
	sourceDriver, err := iofs.New(sources, "migrations")
	if err != nil {
		// Fallback to root
		sourceDriver, err = iofs.New(sources, ".")
		if err != nil {
			return nil, err
		}
	}

	dbDriver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, err
	}

	m, err := migrate.NewWithInstance(
		"iofs",
		sourceDriver,
		"postgres",
		dbDriver,
	)
	if err != nil {
		return nil, err
	}

	return m, nil
}

// Up 应用所有未执行的 up migration（按文件名序号升序）
func Up(ctx context.Context, db *sql.DB, sources fs.FS) error {
	m, err := getMigrateInstance(db, sources)
	if err != nil {
		return err
	}
	defer m.Close()

	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

// Down 回滚 steps 个 migration（按文件名序号降序）；steps=-1 表示回滚到 0
func Down(ctx context.Context, db *sql.DB, sources fs.FS, steps int) error {
	m, err := getMigrateInstance(db, sources)
	if err != nil {
		return err
	}
	defer m.Close()

	if steps == -1 {
		err = m.Down()
	} else if steps > 0 {
		err = m.Steps(-steps)
	} else {
		return errors.New("invalid steps: must be -1 or greater than 0")
	}

	if err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}

// Version 返回当前 migration 版本号 + dirty 标志（true 表示上次 migration 中断）
func Version(ctx context.Context, db *sql.DB) (version uint, dirty bool, err error) {
	if db == nil {
		return 0, false, errors.New("database connection is nil")
	}

	// Option B: Query schema_migrations directly, removing FS dependency
	err = db.QueryRow("SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&version, &dirty)
	if err != nil {
		// If the schema_migrations table doesn't exist or has no rows, it's version 0
		return 0, false, nil
	}
	return version, dirty, nil
}
