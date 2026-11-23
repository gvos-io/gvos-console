-- 003_tasks.sql — console_tasks table (data-model §3.8; FR-TASK-001/002).
CREATE TABLE IF NOT EXISTS console_tasks (
  id uuid PRIMARY KEY,
  type varchar(32) NOT NULL,
  status varchar(16) NOT NULL DEFAULT 'pending',
  created_by uuid NOT NULL REFERENCES console_users(id) ON DELETE CASCADE,
  tenant_scope varchar(64),
  request jsonb NOT NULL,
  progress int NOT NULL DEFAULT 0,
  result_uri text NOT NULL DEFAULT '',
  error_message text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  started_at timestamptz,
  finished_at timestamptz
);
CREATE INDEX IF NOT EXISTS console_tasks_created_by_idx ON console_tasks (created_by, created_at DESC);
CREATE INDEX IF NOT EXISTS console_tasks_pending_idx ON console_tasks (created_at) WHERE status IN ('pending', 'running');
