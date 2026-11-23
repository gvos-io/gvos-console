// Migration runner + admin bootstrap (FR-PLAT-003 first-install seed).
// Migrations are ordered SQL files applied once, tracked in
// console_migrations (data-model §1.5: only-add semantics).
package server

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log"
	"sort"

	"github.com/gvos-io/gvos-console/api/internal/auth"
)

//go:embed all:migrations
var migrationsFS embed.FS

func (a *App) migrate(ctx context.Context) error {
	if _, err := a.ddl.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS console_migrations (
		  name text PRIMARY KEY,
		  applied_at timestamptz NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("migration table: %w", err)
	}

	entries, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(entries)

	for _, name := range entries {
		var exists bool
		if err := a.ddl.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM console_migrations WHERE name = $1)`, name).
			Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sql, err := migrationsFS.ReadFile(name)
		if err != nil {
			return err
		}
		tx, err := a.ddl.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO console_migrations (name) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		log.Printf("migration applied: %s", name)
	}
	return nil
}

// bootstrapAdmin creates the first super_admin only when no user
// exists (FR-PLAT-003: CONSOLE_BOOTSTRAP_PASSWORD or a random
// password printed to the log exactly once).
func (a *App) bootstrapAdmin(ctx context.Context) error {
	var count int
	if err := a.ddl.QueryRow(ctx,
		`SELECT count(*) FROM console_users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	password := a.cfg.BootstrapPassword
	generated := false
	if password == "" {
		b := make([]byte, 12)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		password = hex.EncodeToString(b)
		generated = true
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	var userID, roleID string
	if err := a.ddl.QueryRow(ctx, `
		INSERT INTO console_users (id, username, password_hash, display_name, status)
		VALUES (gen_random_uuid(), 'admin', $1, 'Administrator', 'active')
		RETURNING id`, hash).Scan(&userID); err != nil {
		return err
	}
	if err := a.ddl.QueryRow(ctx, `
		SELECT id FROM console_roles WHERE code = 'super_admin'`).Scan(&roleID); err != nil {
		return err
	}
	if _, err := a.ddl.Exec(ctx, `
		INSERT INTO console_user_roles (user_id, role_id) VALUES ($1, $2)`,
		userID, roleID); err != nil {
		return err
	}

	if generated {
		// One-time display; not stored anywhere else.
		log.Printf("BOOTSTRAP admin password (shown once): %s", password)
	} else {
		log.Printf("BOOTSTRAP admin created from CONSOLE_BOOTSTRAP_PASSWORD")
	}
	return nil
}
