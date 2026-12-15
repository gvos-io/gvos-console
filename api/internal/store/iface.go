// Store interface: the narrow surface the server package consumes.
// Kept as an interface so tests can run handlers against a fake
// without a live Postgres (the concrete PGStore lives in store.go).
package store

import (
	"context"
	"time"
)

// Store is consumed by the server package via this interface.
type Store interface {
	UserByUsername(ctx context.Context, username string) (*User, error)
	UserByID(ctx context.Context, id string) (*User, error)
	UserStatus(ctx context.Context, id string) (string, error)
	ListUsers(ctx context.Context) ([]map[string]any, error)
	CreateUser(ctx context.Context, u *User) error
	UpdateUser(ctx context.Context, id string, displayName, status *string, roles []string, tenantID *string) error
	SetPassword(ctx context.Context, id, hash string) error
	ListRoles(ctx context.Context) ([]map[string]any, error)
	TouchLogin(ctx context.Context, userID string) error
	InsertAudit(ctx context.Context, a *AuditLog) error
	ListAudits(ctx context.Context, actorID, action, cursor string, limit int) (*AuditPage, error)
	// PutIdem is audit-only (the console no longer replays money
	// responses — core's withIdempotency is the dedup authority).
	PutIdem(ctx context.Context, rec *IdemRecord) error
	Ping(ctx context.Context) error
	Close()

	// Tasks (FR-TASK-001/002).
	CreateTask(ctx context.Context, t *Task) error
	ClaimNextTask(ctx context.Context) (*Task, error)
	TaskRunning(ctx context.Context, id string) error
	TaskProgress(ctx context.Context, id string, rows int) error
	TaskSucceeded(ctx context.Context, id string) error
	TaskFailed(ctx context.Context, id, message string) error
	TaskResult(ctx context.Context, id, resultURI string) error
	ListTasks(ctx context.Context, userID string) ([]Task, error)
	TaskByID(ctx context.Context, id string) (*Task, error)

	// Housekeeping (data-model §7).
	DeleteExpiredIdem(ctx context.Context) (int64, error)
	DeleteStaleTasks(ctx context.Context, retention time.Duration) (int64, error)
	// FailStaleRunningTasks fails 'running' tasks abandoned by a dead
	// worker (crash/deploy) once they exceed the runtime limit.
	FailStaleRunningTasks(ctx context.Context, olderThan time.Duration) (int64, error)

	// Alerts (FR-RT-002).
	UpsertAlert(ctx context.Context, a *Alert) error
	ListAlerts(ctx context.Context, status, severity string, limit int) ([]Alert, error)

	// Ops extras (approvals / CRM notes / tickets).
	CreateApproval(ctx context.Context, a *Approval) error
	ListApprovals(ctx context.Context, status string, limit int) ([]Approval, error)
	GetApproval(ctx context.Context, id string) (*Approval, error)
	DecideApproval(ctx context.Context, id, status, decidedBy, note string) error
	AddAccountNote(ctx context.Context, n *AccountNote) error
	ListAccountNotes(ctx context.Context, accountID string, limit int) ([]AccountNote, error)
	CreateTicket(ctx context.Context, t *Ticket) error
	GetTicket(ctx context.Context, id string) (*Ticket, error)
	ListTickets(ctx context.Context, status, accountID string, limit int) ([]Ticket, error)
	UpdateTicketStatus(ctx context.Context, id, status string) error
}

// Pooler is the DDL surface used by migrations/bootstrap.
type Pooler interface {
	Exec(ctx context.Context, sql string, args ...any) (CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) Row
	Begin(ctx context.Context) (Tx, error)
}

// Tx is the transaction surface migrations need.
type Tx interface {
	Exec(ctx context.Context, sql string, args ...any) (CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) Row
	Rollback(ctx context.Context) error
	Commit(ctx context.Context) error
}
