CREATE TABLE IF NOT EXISTS console_meta (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    schema_version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS workspaces (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    schema_version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- task-1.6：原 index_jobs / memory_operations / eval_runs 占位表已删 —— 它们被各域真实表
-- 取代（0002 jobs / 0003 memory_ops / 0004 eval_runs），是死脚手架；且 eval_runs 与 0004
-- 同名致 collision（0004 CREATE IF NOT EXISTS no-op → CREATE INDEX(started_at) 缺列失败，
-- 全量 migrate 在真 PG 必炸）。0001 仅保 console_meta + workspaces 基础表。
