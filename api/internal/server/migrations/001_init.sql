-- 001_init.sql — console-domain schema (data-model.md §3).
-- Only console tables; no accounts/cdr/rates mirrors (hard boundary).
CREATE TABLE IF NOT EXISTS console_users (
  id uuid PRIMARY KEY,
  username varchar(64) NOT NULL UNIQUE,
  password_hash text NOT NULL,
  display_name varchar(128) NOT NULL DEFAULT '',
  email varchar(256),
  tenant_id varchar(64),
  status varchar(16) NOT NULL DEFAULT 'active',
  last_login_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS console_users_tenant_idx ON console_users (tenant_id);
CREATE INDEX IF NOT EXISTS console_users_status_idx ON console_users (status);

CREATE TABLE IF NOT EXISTS console_roles (
  id uuid PRIMARY KEY,
  code varchar(64) NOT NULL UNIQUE,
  name varchar(128) NOT NULL,
  description text NOT NULL DEFAULT '',
  is_system boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS console_permissions (
  id uuid PRIMARY KEY,
  code varchar(128) NOT NULL UNIQUE,
  name varchar(128) NOT NULL,
  module varchar(64) NOT NULL
);

CREATE TABLE IF NOT EXISTS console_user_roles (
  user_id uuid NOT NULL REFERENCES console_users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES console_roles(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS console_role_permissions (
  role_id uuid NOT NULL REFERENCES console_roles(id) ON DELETE CASCADE,
  permission_id uuid NOT NULL REFERENCES console_permissions(id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS console_audit_logs (
  id uuid PRIMARY KEY,
  actor_user_id uuid REFERENCES console_users(id) ON DELETE SET NULL,
  actor_username varchar(64) NOT NULL DEFAULT '',
  action varchar(64) NOT NULL,
  resource_type varchar(64) NOT NULL DEFAULT '',
  resource_id varchar(128) NOT NULL DEFAULT '',
  request_id varchar(64) NOT NULL DEFAULT '',
  ip inet,
  user_agent varchar(512) NOT NULL DEFAULT '',
  success boolean NOT NULL,
  error_code varchar(64) NOT NULL DEFAULT '',
  payload_digest varchar(128) NOT NULL DEFAULT '',
  detail jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS console_audit_logs_created_idx ON console_audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS console_audit_logs_actor_idx ON console_audit_logs (actor_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS console_audit_logs_action_idx ON console_audit_logs (action, created_at DESC);

CREATE TABLE IF NOT EXISTS console_idempotency_keys (
  id uuid PRIMARY KEY,
  user_id uuid NOT NULL,
  idem_key varchar(128) NOT NULL,
  route varchar(128) NOT NULL,
  request_hash varchar(64) NOT NULL,
  response_status int NOT NULL,
  response_body jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL DEFAULT now() + interval '24 hours',
  CONSTRAINT console_idem_uq UNIQUE (user_id, idem_key, route)
);
CREATE INDEX IF NOT EXISTS console_idem_expires_idx ON console_idempotency_keys (expires_at);

-- P1 placeholder: task table ships with FR-TASK-001, not M0.
