-- task-6.1 §3 In Scope migration 0004 eval_runs（D3 ADR-003 schema_version + 持久化）
CREATE TABLE IF NOT EXISTS eval_runs (
    eval_run_id      TEXT PRIMARY KEY,
    workspace_id     TEXT NOT NULL,
    status           TEXT NOT NULL,                 -- running / succeeded / failed / cancelled
    config_snapshot  JSONB NOT NULL DEFAULT '{}'::jsonb,
    metrics          JSONB NOT NULL DEFAULT '{}'::jsonb,
    case_results     JSONB NOT NULL DEFAULT '[]'::jsonb,
    started_at       TIMESTAMPTZ NOT NULL,
    finished_at      TIMESTAMPTZ,                   -- null = running
    schema_version   TEXT NOT NULL,                 -- v1.0 = "v1"
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 最近 N runs (按 workspace_id desc 时间)：service.ListRecentEvalRuns 主索引
CREATE INDEX IF NOT EXISTS idx_eval_runs_workspace_started ON eval_runs (workspace_id, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_eval_runs_status_started    ON eval_runs (status, started_at DESC);
