-- task-5.1 memory_ops 持久化 schema（spec §3 + §5.3）。
--
-- 字段映射 contractv1.MemoryOperation（PRD §Implementation Phases · Phase 5 验收）：
-- 显式 schema_version 列对齐 D3 ADR 同款 schema 演进约定（v1.0 固定 'v1'）；
-- op_type CHECK 约束限定 v1.0 三种操作（pin / deprecate / soft_delete），
-- hard delete v1.x 扩允许值（spec §3 Out-of-Scope）。
--
-- 索引选型（同 0002_jobs 模式）：
--  - (memory_id, created_at DESC) — UI 详情页"按 memory 看 op history"用
--  - (op_type, created_at DESC) — 审计/统计"按操作类型时序拉记录"用

CREATE TABLE IF NOT EXISTS memory_ops (
    id TEXT PRIMARY KEY,
    memory_id TEXT NOT NULL,
    op_type TEXT NOT NULL CHECK (op_type IN ('pin', 'deprecate', 'soft_delete')),
    actor TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    schema_version TEXT NOT NULL DEFAULT 'v1',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb
);

-- memory_id + created_at 复合索引（UI 详情按 memory 拉 op history 倒序）
CREATE INDEX IF NOT EXISTS idx_memory_ops_memory_created
    ON memory_ops(memory_id, created_at DESC);

-- op_type + created_at 复合索引（审计/统计按操作类型时序拉记录）
CREATE INDEX IF NOT EXISTS idx_memory_ops_optype_created
    ON memory_ops(op_type, created_at DESC);
