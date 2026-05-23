-- task-6.1 §3 migration 0004 down — 反向 DROP
DROP INDEX IF EXISTS idx_eval_runs_status_started;
DROP INDEX IF EXISTS idx_eval_runs_workspace_started;
DROP TABLE IF EXISTS eval_runs;
