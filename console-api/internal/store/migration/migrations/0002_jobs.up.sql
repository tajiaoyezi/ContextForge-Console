-- task-3.1 jobs metadata 持久化 schema（spec §3 + §5.3 + dispatch §5.2）。
-- 新表 `jobs`（task-3.1 完整 schema）。注：task-1.4 0001_init 曾建 `index_jobs` 占位表，
-- 已由 task-1.6 删除 —— 它是被本 `jobs` 表取代的死占位表（与 0004 eval_runs collision 同源）。
--
-- 字段映射 contractv1.IndexJob must-have（PRD §Technical Approach）+ store.JobRecord
-- 扩展（retry_of / last_sync_error / last_synced_at — reconciler 元数据，R5 缓解）。
-- metadata JSONB 留扩展位（spec §5.2 不绑死 Core 内部 schema，D1）。

CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL,
    status TEXT NOT NULL,
    trigger_source TEXT NOT NULL,
    stage TEXT NOT NULL DEFAULT '',
    processed_files INT NOT NULL DEFAULT 0,
    total_files INT NOT NULL DEFAULT 0,
    failed_files INT NOT NULL DEFAULT 0,
    skipped_files INT NOT NULL DEFAULT 0,
    error_message TEXT,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    last_heartbeat_at TIMESTAMPTZ,
    retry_of TEXT,
    last_sync_error TEXT NOT NULL DEFAULT '',
    last_synced_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    schema_version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- workspace_id + status 复合索引（List by workspace + filter by status 用）
CREATE INDEX IF NOT EXISTS idx_jobs_workspace_status ON jobs(workspace_id, status);

-- status + last_heartbeat_at 部分索引（reconciler tick 拉 active 任务用；
-- WHERE 子句限制 active 状态，避免索引膨胀）
CREATE INDEX IF NOT EXISTS idx_jobs_status_heartbeat
    ON jobs(status, last_heartbeat_at)
    WHERE status IN ('queued', 'running');
