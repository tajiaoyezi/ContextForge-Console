package store

// task-5.2 (ADR-003 D3) —— memory_ops store backend 选择（env opt-in；默认 InMemory）。
// RED 骨架：返回 nil store（使选择逻辑单测因断言失败而红），GREEN 阶段填实。

import "context"

func SelectMemoryOpsStore(ctx context.Context, backend, dsn string) (MemoryOpsStore, func(), error) {
	return nil, func() {}, nil
}
