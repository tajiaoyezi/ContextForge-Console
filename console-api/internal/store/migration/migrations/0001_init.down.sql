-- task-1.6：0001 不再建 index_jobs/memory_operations/eval_runs（见 .up.sql）；
-- 真实 eval_runs/memory_ops/jobs 由 0004/0003/0002 各自 down 管。
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS console_meta;
