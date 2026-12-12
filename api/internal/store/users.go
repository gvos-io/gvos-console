// PG implementations for console user/role management (FR-SYS-002).
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrUnknownRole is returned when a role code does not exist in
// console_roles. Handlers map it to 400 — an unknown role is caller
// input, not a server fault (it used to surface as a bare pgx
// ErrNoRows and answer 500).
var ErrUnknownRole = errors.New("unknown role")

// ListUsers returns operators with roles aggregated (jsonb).
func (s *PGStore) ListUsers(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.username, u.display_name, COALESCE(u.tenant_id,''), u.status,
		       u.last_login_at, u.created_at,
		       COALESCE(json_agg(r.code) FILTER (WHERE r.code IS NOT NULL), '[]') AS roles
		FROM console_users u
		LEFT JOIN console_user_roles ur ON ur.user_id = u.id
		LEFT JOIN console_roles r ON r.id = ur.role_id
		GROUP BY u.id
		ORDER BY u.created_at DESC
		LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []map[string]any{}
	for rows.Next() {
		var id, username, displayName, tenantID, status string
		var lastLogin, createdAt interface{}
		var rolesJSON string
		if err := rows.Scan(&id, &username, &displayName, &tenantID, &status,
			&lastLogin, &createdAt, &rolesJSON); err != nil {
			return nil, err
		}
		users = append(users, map[string]any{
			"id": id, "username": username, "display_name": displayName,
			"tenant_id": tenantID, "status": status,
			"last_login_at": lastLogin, "created_at": createdAt,
			"roles": rolesJSON, // string JSON; frontend parses
		})
	}
	return users, rows.Err()
}

// CreateUser inserts the user + role bindings in one transaction.
func (s *PGStore) CreateUser(ctx context.Context, u *User) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO console_users (id, username, password_hash, display_name, email, tenant_id, status)
		VALUES ($1, $2, $3, $4, NULLIF($5,''), NULLIF($6,''), $7)`,
		u.ID, u.Username, u.PasswordHash, u.DisplayName, u.Email, u.TenantID, u.Status); err != nil {
		return wrapUnique(err, "username exists")
	}
	for _, role := range u.Roles {
		var roleID string
		if err := tx.QueryRow(ctx,
			`SELECT id FROM console_roles WHERE code = $1`, role).Scan(&roleID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("%w %q", ErrUnknownRole, role)
			}
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO console_user_roles (user_id, role_id) VALUES ($1, $2)`,
			u.ID, roleID); err != nil {
			return wrapUnique(err, "role binding conflict")
		}
	}
	return tx.Commit(ctx)
}

// wrapUnique translates a PG unique-constraint violation (SQLSTATE
// 23505) into the sentinel ErrDuplicate so handlers can 409; string
// matching on error text is fragile across pgx versions.
func wrapUnique(err error, msg string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return &ErrDuplicate{Message: msg}
	}
	return err
}

// ErrDuplicate is returned for unique-constraint conflicts.
type ErrDuplicate struct{ Message string }

func (e *ErrDuplicate) Error() string { return e.Message }

// UpdateUser patches mutable fields; roles replace the whole set
// when non-nil (nil = untouched).
func (s *PGStore) UpdateUser(ctx context.Context, id string, displayName, status *string, roles []string, tenantID *string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if displayName != nil {
		if _, err := tx.Exec(ctx,
			`UPDATE console_users SET display_name = $2, updated_at = now() WHERE id = $1`,
			id, *displayName); err != nil {
			return err
		}
	}
	if status != nil {
		if _, err := tx.Exec(ctx,
			`UPDATE console_users SET status = $2, updated_at = now() WHERE id = $1`,
			id, *status); err != nil {
			return err
		}
	}
	if tenantID != nil {
		if _, err := tx.Exec(ctx,
			`UPDATE console_users SET tenant_id = NULLIF($2,''), updated_at = now() WHERE id = $1`,
			id, *tenantID); err != nil {
			return err
		}
	}
	if roles != nil {
		if _, err := tx.Exec(ctx,
			`DELETE FROM console_user_roles WHERE user_id = $1`, id); err != nil {
			return err
		}
		for _, role := range roles {
			var roleID string
			if err := tx.QueryRow(ctx,
				`SELECT id FROM console_roles WHERE code = $1`, role).Scan(&roleID); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return fmt.Errorf("%w %q", ErrUnknownRole, role)
				}
				return err
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO console_user_roles (user_id, role_id) VALUES ($1, $2)`,
				id, roleID); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

// SetPassword replaces the password hash.
func (s *PGStore) SetPassword(ctx context.Context, id, hash string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE console_users SET password_hash = $2, updated_at = now() WHERE id = $1`,
		id, hash)
	return err
}

// ListRoles returns role codes with their permission arrays.
func (s *PGStore) ListRoles(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.code, r.name, r.description, r.is_system,
		       COALESCE(json_agg(p.code) FILTER (WHERE p.code IS NOT NULL), '[]') AS perms
		FROM console_roles r
		LEFT JOIN console_role_permissions rp ON rp.role_id = r.id
		LEFT JOIN console_permissions p ON p.id = rp.permission_id
		GROUP BY r.id
		ORDER BY r.created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []map[string]any{}
	for rows.Next() {
		var code, name, desc string
		var isSystem bool
		var permsJSON string
		if err := rows.Scan(&code, &name, &desc, &isSystem, &permsJSON); err != nil {
			return nil, err
		}
		roles = append(roles, map[string]any{
			"code": code, "name": name, "description": desc,
			"is_system": isSystem, "perms": permsJSON,
		})
	}
	return roles, rows.Err()
}
