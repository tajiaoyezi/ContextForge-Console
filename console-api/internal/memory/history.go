// task-5.1 §5.3 — HistoryFilter + ListOperationHistory 内部 filter 转换。
//
// HistoryFilter 是 service 层向调用方暴露的 filter 类型；service 内部转换为
// store.MemoryOpsFilter 直传 store 层。分文件而非合并入 service.go 是为了让
// history 维度的 filter / 默认值约束（Limit 默认 50/上限 200）独立演进，
// 与 mutation 三方法 service.go 职责分离。
package memory

import (
	"time"

	"github.com/tajiaoyezi/ContextForge-Console/console-api/internal/store"
)

// OpType service 层操作类型枚举（v1.0 三种；与 store.MemoryOpRecord.OpType
// string 字段约定一致；handler 层/前端转 string 暴露给 UI）。
type OpType string

const (
	OpPin        OpType = "pin"
	OpDeprecate  OpType = "deprecate"
	OpSoftDelete OpType = "soft_delete"
)

// HistoryFilter ListOperationHistory 入参 filter。
//   - MemoryID 限定单 memory（空 → 不过滤）
//   - OpType 限定操作类型（空字符串 OpType("") → 不过滤）
//   - Since/Until 半开窗口 [Since, Until)；nil 视为不限
//   - Limit 默认 50；上限 200（store 层兜底约束）
type HistoryFilter struct {
	MemoryID string
	OpType   OpType
	Since    *time.Time
	Until    *time.Time
	Limit    int
}

// toStoreFilter 把 service 层 HistoryFilter 转 store.MemoryOpsFilter（store 层
// 的 OpType 用 string，因 store 不绑死 service 层枚举类型）。
func (f HistoryFilter) toStoreFilter() store.MemoryOpsFilter {
	return store.MemoryOpsFilter{
		MemoryID: f.MemoryID,
		OpType:   string(f.OpType),
		Since:    f.Since,
		Until:    f.Until,
		Limit:    f.Limit,
	}
}
