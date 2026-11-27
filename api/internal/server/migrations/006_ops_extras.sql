-- M3 extras: topup approvals, CRM notes, lightweight tickets (console-domain).
CREATE TABLE IF NOT EXISTS console_approvals (
    id            UUID PRIMARY KEY,
    kind          VARCHAR(32) NOT NULL,          -- topup
    status        VARCHAR(16) NOT NULL DEFAULT 'pending', -- pending|approved|rejected
    requested_by  UUID NOT NULL REFERENCES console_users(id),
    decided_by    UUID REFERENCES console_users(id),
    resource_type VARCHAR(64) NOT NULL DEFAULT 'account',
    resource_id   VARCHAR(128) NOT NULL,
    payload       JSONB NOT NULL DEFAULT '{}',
    note          TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS console_approvals_status_idx ON console_approvals (status, created_at DESC);

CREATE TABLE IF NOT EXISTS console_account_notes (
    id          UUID PRIMARY KEY,
    account_id  VARCHAR(64) NOT NULL,
    author_id   UUID NOT NULL REFERENCES console_users(id),
    body        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS console_account_notes_acct_idx ON console_account_notes (account_id, created_at DESC);

CREATE TABLE IF NOT EXISTS console_tickets (
    id          UUID PRIMARY KEY,
    title       VARCHAR(200) NOT NULL,
    body        TEXT NOT NULL DEFAULT '',
    status      VARCHAR(16) NOT NULL DEFAULT 'open', -- open|in_progress|done|closed
    created_by  UUID NOT NULL REFERENCES console_users(id),
    assignee_id UUID REFERENCES console_users(id),
    account_id  VARCHAR(64) NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS console_tickets_status_idx ON console_tickets (status, updated_at DESC);
