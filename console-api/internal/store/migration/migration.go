package migration

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
)

// Up 应用所有未执行的 up migration（按文件名序号升序）
func Up(ctx context.Context, db *sql.DB, sources fs.FS) error {
	// Stub: fail for RED test
	return errors.New("stub: migration Up not implemented")
}

// Down 回滚 steps 个 migration（按文件名序号降序）；steps=-1 表示回滚到 0
func Down(ctx context.Context, db *sql.DB, sources fs.FS, steps int) error {
	// Stub: fail for RED test
	return errors.New("stub: migration Down not implemented")
}

// Version 返回当前 migration 版本号 + dirty 标志（true 表示上次 migration 中断）
func Version(ctx context.Context, db *sql.DB) (version uint, dirty bool, err error) {
	// Stub: fail for RED test
	return 0, false, errors.New("stub: migration Version not implemented")
}
