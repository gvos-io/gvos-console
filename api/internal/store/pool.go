// store package type aliases bridging the concrete pgx types onto the
// Pooler interface so migrations work against the interface.
package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CommandTag = pgconn.CommandTag
type Row = pgx.Row

type poolAdapter struct{ p *pgxpool.Pool }

func (a *poolAdapter) Exec(ctx context.Context, sql string, args ...any) (CommandTag, error) {
	return a.p.Exec(ctx, sql, args...)
}

func (a *poolAdapter) QueryRow(ctx context.Context, sql string, args ...any) Row {
	return a.p.QueryRow(ctx, sql, args...)
}

func (a *poolAdapter) Begin(ctx context.Context) (Tx, error) {
	return a.p.Begin(ctx)
}

// Pool returns the DDL surface used by migrations and bootstrap.
func (s *PGStore) Pool() Pooler { return &poolAdapter{s.pool} }
