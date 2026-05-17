// console-api — ContextForge Console BFF Go module (task-1.2 foundation)。
// PRD §Constraints「运行时」：Go 版本工程初始化时显式锁定（不用 Go 1.2x+ 模糊表述）。
// Contract v1 适配层仅依赖 Go 标准库（context/time/encoding/json + go/parser 等），
// 不引入真实 Core SDK / Core 内部包（ADR-001 D1 / task-1.2 §5.2）。
module github.com/tajiaoyezi/ContextForge-Console/console-api

go 1.26.3
