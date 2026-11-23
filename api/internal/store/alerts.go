// Alert persistence (FR-RT-002): upsert-by-fingerprint (Alertmanager
// resends both firing and resolved states for the same alert).
package store

import (
	"context"
	"time"
)

type Alert struct {
	ID           string
	Fingerprint  string
	Status       string // firing | resolved
	Name         string
	Severity     string
	Instance     string
	Annotations  string // JSON
	Labels       string // JSON
	StartsAt     time.Time
	ResolvedAt   *time.Time
	GeneratorURL string
	CreatedAt    time.Time
}

// UpsertAlert inserts a new alert or updates status/resolved time.
func (s *PGStore) UpsertAlert(ctx context.Context, a *Alert) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO console_alerts
		  (id, fingerprint, status, name, severity, instance, annotations, labels, starts_at, generator_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8::jsonb, $9, $10)
		ON CONFLICT (fingerprint) DO UPDATE SET
		  status = EXCLUDED.status,
		  resolved_at = CASE WHEN EXCLUDED.status = 'resolved' THEN now() ELSE NULL END`,
		a.ID, a.Fingerprint, a.Status, a.Name, a.Severity, a.Instance,
		a.Annotations, a.Labels, a.StartsAt, a.GeneratorURL)
	return err
}

// ListAlerts: newest-first, filterable by status/severity.
func (s *PGStore) ListAlerts(ctx context.Context, status, severity string, limit int) ([]Alert, error) {
	args := []any{limit}
	where := "WHERE 1=1"
	if status != "" {
		args = append(args, status)
		where += ` AND status = $` + itoa(len(args))
	}
	if severity != "" {
		args = append(args, severity)
		where += ` AND severity = $` + itoa(len(args))
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, fingerprint, status, name, COALESCE(severity,''), COALESCE(instance,''),
		       COALESCE(annotations::text,'{}'), COALESCE(labels::text,'{}'),
		       starts_at, resolved_at, created_at
		FROM console_alerts `+where+`
		ORDER BY created_at DESC
		LIMIT $1`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	alerts := []Alert{}
	for rows.Next() {
		var a Alert
		if err := rows.Scan(&a.ID, &a.Fingerprint, &a.Status, &a.Name, &a.Severity, &a.Instance,
			&a.Annotations, &a.Labels, &a.StartsAt, &a.ResolvedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
