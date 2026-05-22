package schemaversion

import (
	"fmt"
)

// Column 是领域持久化记录上的 schema_version 列名常量
const Column = "schema_version"

// Versioned 是带 schema_version 的领域记录接口
type Versioned interface {
	SchemaVersion() uint
}

// WithVersion 把 record 的 SchemaVersion 写入 fields map 的 `schema_version` 键
func WithVersion(record Versioned, fields map[string]any) {
	if fields == nil {
		return
	}
	fields[Column] = record.SchemaVersion()
}

// ValidateRead 校验 fields 中的 schema_version 与 expected 一致；
// dirty=true（不一致）→ 返回 error 含 expected / actual 上下文
func ValidateRead(fields map[string]any, expected uint) error {
	if fields == nil {
		return fmt.Errorf("fields map is nil")
	}
	val, ok := fields[Column]
	if !ok {
		return fmt.Errorf("missing key %s", Column)
	}

	var actual uint
	switch v := val.(type) {
	case uint:
		actual = v
	case int:
		actual = uint(v)
	case int64:
		actual = uint(v)
	case int32:
		actual = uint(v)
	case float64:
		actual = uint(v)
	default:
		return fmt.Errorf("invalid type for %s: %T", Column, val)
	}

	if actual != expected {
		return fmt.Errorf("version mismatch: expected %d, got %d", expected, actual)
	}
	return nil
}
