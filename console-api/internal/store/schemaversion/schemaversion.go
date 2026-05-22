package schemaversion

import "errors"

// Column 是领域持久化记录上的 schema_version 列名常量
const Column = "schema_version"

// Versioned 是带 schema_version 的领域记录接口
type Versioned interface {
	SchemaVersion() uint
}

// WithVersion 把 record 的 SchemaVersion 写入 fields map 的 `schema_version` 键
func WithVersion(record Versioned, fields map[string]any) {
	// Stub: left empty for RED test
}

// ValidateRead 校验 fields 中的 schema_version 与 expected 一致；
// dirty=true（不一致）→ 返回 error 含 expected / actual 上下文
func ValidateRead(fields map[string]any, expected uint) error {
	// Stub: fail for RED test
	return errors.New("stub: ValidateRead not implemented")
}
