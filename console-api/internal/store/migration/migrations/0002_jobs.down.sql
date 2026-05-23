-- 反向 0002_jobs.up.sql
DROP INDEX IF EXISTS idx_jobs_status_heartbeat;
DROP INDEX IF EXISTS idx_jobs_workspace_status;
DROP TABLE IF EXISTS jobs;
