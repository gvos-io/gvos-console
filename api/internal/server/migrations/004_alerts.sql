-- 004_alerts.sql — alert center storage (FR-RT-002).
CREATE TABLE IF NOT EXISTS console_alerts (
  id uuid PRIMARY KEY,
  fingerprint varchar(256) NOT NULL UNIQUE,
  status varchar(16) NOT NULL, -- firing | resolved
  name varchar(256) NOT NULL DEFAULT '',
  severity varchar(32) NOT NULL DEFAULT '',
  instance varchar(256) NOT NULL DEFAULT '',
  annotations jsonb NOT NULL DEFAULT '{}',
  labels jsonb NOT NULL DEFAULT '{}',
  starts_at timestamptz,
  resolved_at timestamptz,
  generator_url text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS console_alerts_status_idx ON console_alerts (status, created_at DESC);
CREATE INDEX IF NOT EXISTS console_alerts_severity_idx ON console_alerts (severity, created_at DESC);
