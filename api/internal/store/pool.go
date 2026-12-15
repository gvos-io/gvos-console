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

// poolAdapter satisfies Pooler on top of *pgxpool.Pool. Exec and
// QueryRow come from the embedded pool verbatim — its signatures
// already match the interface through the CommandTag/Row aliases —
// so the only method left to adapt is Begin, whose pgx.Tx result Go
// will not covariantly match the store.Tx the interface promises
// (pgx.Tx DOES implement store.Tx; the return type just differs).
type poolAdapter struct{ *pgxpool.Pool }

func (a *poolAdapter) Begin(ctx context.Context) (Tx, error) {
	return a.Pool.Begin(ctx)
}

// Pool returns the DDL surface used by migrations and bootstrap.
func (s *PGStore) Pool() Pooler { return &poolAdapter{s.pool} }
