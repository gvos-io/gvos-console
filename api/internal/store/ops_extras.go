package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Approval struct {
	ID           string
	Kind         string
	Status       string
	RequestedBy  string
	DecidedBy    string
	ResourceType string
	ResourceID   string
	Payload      json.RawMessage
	Note         string
	CreatedAt    time.Time
	DecidedAt    *time.Time
}

func (s *PGStore) CreateApproval(ctx context.Context, a *Approval) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	if a.Status == "" {
		a.Status = "pending"
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO console_approvals
		  (id, kind, status, requested_by, resource_type, resource_id, payload, note)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		a.ID, a.Kind, a.Status, a.RequestedBy, a.ResourceType, a.ResourceID, a.Payload, a.Note)
	return err
}

func (s *PGStore) ListApprovals(ctx context.Context, status string, limit int) ([]Approval, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `
		SELECT id, kind, status, requested_by::text, COALESCE(decided_by::text,''),
		       resource_type, resource_id, payload, note, created_at, decided_at
		FROM console_approvals`
	args := []any{}
	if status != "" {
		q += ` WHERE status = $1`
		args = append(args, status)
		q += ` ORDER BY created_at DESC LIMIT $2`
		args = append(args, limit)
	} else {
		q += ` ORDER BY created_at DESC LIMIT $1`
		args = append(args, limit)
	}
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Approval
	for rows.Next() {
		var a Approval
		if err := rows.Scan(&a.ID, &a.Kind, &a.Status, &a.RequestedBy, &a.DecidedBy,
			&a.ResourceType, &a.ResourceID, &a.Payload, &a.Note, &a.CreatedAt, &a.DecidedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *PGStore) GetApproval(ctx context.Context, id string) (*Approval, error) {
	var a Approval
	err := s.pool.QueryRow(ctx, `
		SELECT id, kind, status, requested_by::text, COALESCE(decided_by::text,''),
		       resource_type, resource_id, payload, note, created_at, decided_at
		FROM console_approvals WHERE id = $1`, id).
		Scan(&a.ID, &a.Kind, &a.Status, &a.RequestedBy, &a.DecidedBy,
			&a.ResourceType, &a.ResourceID, &a.Payload, &a.Note, &a.CreatedAt, &a.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *PGStore) DecideApproval(ctx context.Context, id, status, decidedBy, note string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE console_approvals
		SET status = $2, decided_by = $3, note = CASE WHEN $4 = '' THEN note ELSE $4 END,
		    decided_at = now()
		WHERE id = $1 AND status = 'pending'`, id, status, decidedBy, note)
	return err
}

type AccountNote struct {
	ID        string
	AccountID string
	AuthorID  string
	Body      string
	CreatedAt time.Time
}

func (s *PGStore) AddAccountNote(ctx context.Context, n *AccountNote) error {
	if n.ID == "" {
		n.ID = uuid.NewString()
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO console_account_notes (id, account_id, author_id, body)
		VALUES ($1,$2,$3,$4)`, n.ID, n.AccountID, n.AuthorID, n.Body)
	return err
}

func (s *PGStore) ListAccountNotes(ctx context.Context, accountID string, limit int) ([]AccountNote, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, account_id, author_id::text, body, created_at
		FROM console_account_notes WHERE account_id = $1
		ORDER BY created_at DESC LIMIT $2`, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccountNote
	for rows.Next() {
		var n AccountNote
		if err := rows.Scan(&n.ID, &n.AccountID, &n.AuthorID, &n.Body, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

type Ticket struct {
	ID         string
	Title      string
	Body       string
	Status     string
	CreatedBy  string
	AssigneeID string
	AccountID  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (s *PGStore) CreateTicket(ctx context.Context, t *Ticket) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.Status == "" {
		t.Status = "open"
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO console_tickets (id, title, body, status, created_by, assignee_id, account_id)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,'')::uuid,$7)`,
		t.ID, t.Title, t.Body, t.Status, t.CreatedBy, t.AssigneeID, t.AccountID)
	return err
}

func (s *PGStore) GetTicket(ctx context.Context, id string) (*Ticket, error) {
	var t Ticket
	err := s.pool.QueryRow(ctx, `
		SELECT id, title, body, status, created_by::text, COALESCE(assignee_id::text,''),
		       account_id, created_at, updated_at
		FROM console_tickets WHERE id = $1`, id).
		Scan(&t.ID, &t.Title, &t.Body, &t.Status, &t.CreatedBy, &t.AssigneeID,
			&t.AccountID, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *PGStore) ListTickets(ctx context.Context, status, accountID string, limit int) ([]Ticket, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	q := `SELECT id, title, body, status, created_by::text, COALESCE(assignee_id::text,''),
	             account_id, created_at, updated_at FROM console_tickets`
	args := []any{}
	where := []string{}
	if status != "" {
		args = append(args, status)
		where = append(where, "status = $"+itoa(len(args)))
	}
	if accountID != "" {
		args = append(args, accountID)
		where = append(where, "account_id = $"+itoa(len(args)))
	}
	if len(where) > 0 {
		q += " WHERE " + where[0]
		for i := 1; i < len(where); i++ {
			q += " AND " + where[i]
		}
	}
	args = append(args, limit)
	q += " ORDER BY updated_at DESC LIMIT $" + itoa(len(args))
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Ticket
	for rows.Next() {
		var t Ticket
		if err := rows.Scan(&t.ID, &t.Title, &t.Body, &t.Status, &t.CreatedBy, &t.AssigneeID,
			&t.AccountID, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *PGStore) UpdateTicketStatus(ctx context.Context, id, status string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE console_tickets SET status = $2, updated_at = now() WHERE id = $1`, id, status)
	return err
}
