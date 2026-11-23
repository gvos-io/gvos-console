// Package store: console-domain PostgreSQL access (data-model §3).
// Only console tables live here — accounts/rates/CDR stay in core.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type PGStore struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, dsn string) (*PGStore, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("pgxpool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pg ping: %w", err)
	}
	return &PGStore{pool: pool}, nil
}

func (s *PGStore) Close() { s.pool.Close() }

func (s *PGStore) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// ---------------------------------------------------------------------------
// Users

type User struct {
	ID           string
	Username     string
	PasswordHash string
	DisplayName  string
	Email        string
	TenantID     string // empty = ops user
	Status       string
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Roles        []string
	Perms        []string
}

// UserByUsername loads a user with roles and permission codes resolved.
func (s *PGStore) UserByUsername(ctx context.Context, username string) (*User, error) {
	u := &User{}
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.username, u.password_hash, u.display_name,
		       COALESCE(u.email,''), COALESCE(u.tenant_id,''), u.status,
		       u.last_login_at, u.created_at, u.updated_at
		FROM console_users u
		WHERE u.username = $1`, username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName,
			&u.Email, &u.TenantID, &u.Status,
			&u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := s.loadRolesPerms(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *PGStore) UserByID(ctx context.Context, id string) (*User, error) {
	u := &User{}
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.username, u.password_hash, u.display_name,
		       COALESCE(u.email,''), COALESCE(u.tenant_id,''), u.status,
		       u.last_login_at, u.created_at, u.updated_at
		FROM console_users u
		WHERE u.id = $1`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.DisplayName,
			&u.Email, &u.TenantID, &u.Status,
			&u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := s.loadRolesPerms(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// UserStatus is the cheap liveness probe Me uses (one column, no joins).
func (s *PGStore) UserStatus(ctx context.Context, id string) (string, error) {
	var status string
	err := s.pool.QueryRow(ctx,
		`SELECT status FROM console_users WHERE id = $1`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return status, nil
}

func (s *PGStore) loadRolesPerms(ctx context.Context, u *User) error {
	rows, err := s.pool.Query(ctx, `
		SELECT r.code FROM console_user_roles ur
		JOIN console_roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return err
		}
		u.Roles = append(u.Roles, code)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	rows, err = s.pool.Query(ctx, `
		SELECT DISTINCT p.code FROM console_user_roles ur
		JOIN console_role_permissions rp ON rp.role_id = ur.role_id
		JOIN console_permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = $1`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return err
		}
		u.Perms = append(u.Perms, code)
	}
	return rows.Err()
}

// TouchLogin updates last_login_at on successful authentication.
func (s *PGStore) TouchLogin(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE console_users SET last_login_at = now(), updated_at = now() WHERE id = $1`, userID)
	return err
}

// ---------------------------------------------------------------------------
// Audit

type AuditLog struct {
	ID            string
	ActorUserID   string // empty allowed for system tasks
	ActorUsername string
	Action        string
	ResourceType  string
	ResourceID    string
	RequestID     string
	IP            string
	UserAgent     string
	Success       bool
	ErrorCode     string
	PayloadDigest string
	CreatedAt     time.Time
}

// InsertAudit appends one audit row (FR-PLAT-005). Never blocks the
// business response: audit failure is logged, not returned.
func (s *PGStore) InsertAudit(ctx context.Context, a *AuditLog) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO console_audit_logs
		  (id, actor_user_id, actor_username, action, resource_type, resource_id,
		   request_id, ip, user_agent, success, error_code, payload_digest)
		VALUES ($1, NULLIF($2,'')::uuid, $3, $4, $5, $6, $7, NULLIF($8,'')::inet, $9, $10, $11, $12)`,
		a.ID, a.ActorUserID, a.ActorUsername, a.Action, a.ResourceType, a.ResourceID,
		a.RequestID, a.IP, a.UserAgent, a.Success, a.ErrorCode, a.PayloadDigest)
	return err
}

// AuditPage is a cursor page of audit rows (FR-PLAT-005 query API).
type AuditPage struct {
	Items      []AuditLog
	NextCursor string
}

// ListAudits filters by actor/action and paginates newest-first via
// created_at,id keyset cursor (cursor = "<unix-nanos> <uuid>").
func (s *PGStore) ListAudits(ctx context.Context, actorID, action string, cursor string, limit int) (*AuditPage, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	args := []any{limit}
	where := "WHERE 1=1"
	if actorID != "" {
		args = append(args, actorID)
		where += fmt.Sprintf(" AND actor_user_id = $%d", len(args))
	}
	if action != "" {
		args = append(args, action)
		where += fmt.Sprintf(" AND action = $%d", len(args))
	}
	// Keyset: strictly older than (cursor created_at, id).
	beforeAt, beforeID := time.Time{}, ""
	if cursor != "" {
		var ns int64
		if _, err := fmt.Sscanf(cursor, "%d %s", &ns, &beforeID); err != nil || beforeID == "" {
			return nil, errors.New("bad cursor")
		}
		beforeAt = time.Unix(0, ns)
		args = append(args, beforeAt, beforeID)
		where += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d)", len(args)-1, len(args))
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, COALESCE(actor_user_id::text,''), actor_username, action,
		       resource_type, resource_id, request_id, COALESCE(ip::text,''),
		       user_agent, success, error_code, payload_digest, created_at
		FROM console_audit_logs `+where+`
		ORDER BY created_at DESC, id DESC
		LIMIT $1`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	page := &AuditPage{Items: []AuditLog{}}
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(&a.ID, &a.ActorUserID, &a.ActorUsername, &a.Action,
			&a.ResourceType, &a.ResourceID, &a.RequestID, &a.IP,
			&a.UserAgent, &a.Success, &a.ErrorCode, &a.PayloadDigest, &a.CreatedAt); err != nil {
			return nil, err
		}
		page.Items = append(page.Items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(page.Items) == limit {
		last := page.Items[len(page.Items)-1]
		page.NextCursor = fmt.Sprintf("%d %s", last.CreatedAt.UnixNano(), last.ID)
	}
	return page, nil
}

// ---------------------------------------------------------------------------
// Idempotency (data-model §3.7)

type IdemRecord struct {
	UserID         string
	IdemKey        string
	Route          string
	RequestHash    string
	ResponseStatus int
	ResponseBody   []byte
	ExpiresAt      time.Time
}

// GetIdem returns the stored first response for (user, key, route).
func (s *PGStore) GetIdem(ctx context.Context, userID, key, route string) (*IdemRecord, error) {
	rec := &IdemRecord{}
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, idem_key, route, request_hash, response_status, response_body, expires_at
		FROM console_idempotency_keys
		WHERE user_id = $1 AND idem_key = $2 AND route = $3`,
		userID, key, route).
		Scan(&rec.UserID, &rec.IdemKey, &rec.Route, &rec.RequestHash,
			&rec.ResponseStatus, &rec.ResponseBody, &rec.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// PutIdem stores the first response. Request-hash mismatch on the
// same key is a 409 IDEMPOTENCY_CONFLICT condition for the caller.
func (s *PGStore) PutIdem(ctx context.Context, rec *IdemRecord) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO console_idempotency_keys
		  (id, user_id, idem_key, route, request_hash, response_status, response_body, expires_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7, $8)`,
		uuid.NewString(), rec.UserID, rec.IdemKey, rec.Route, rec.RequestHash,
		rec.ResponseStatus, rec.ResponseBody, rec.ExpiresAt)
	return err
}

// DeleteExpiredIdem purges aged-out records (data-model §7: daily).
func (s *PGStore) DeleteExpiredIdem(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM console_idempotency_keys WHERE expires_at < now()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// DeleteStaleTasks purges finished tasks older than the retention.
func (s *PGStore) DeleteStaleTasks(ctx context.Context, retention time.Duration) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM console_tasks
		WHERE status IN ('succeeded','failed','cancelled')
		  AND finished_at < now() - $1::interval`, retention.String())
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ---------------------------------------------------------------------------
// Health

func (s *PGStore) Health(ctx context.Context) bool {
	return s.pool.Ping(ctx) == nil
}
