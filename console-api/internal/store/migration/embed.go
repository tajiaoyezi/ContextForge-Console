package migration

// task-3.4 (issue #41) —— 生产侧 migration 文件 embed（现仅测试侧 testMigrationsFS embed）。
// startup 应用 migration（main.go store=pg 路径）经 MigrationsFS 传 Up(ctx, db, MigrationsFS)。

import "embed"

//go:embed migrations/*.sql
var MigrationsFS embed.FS
