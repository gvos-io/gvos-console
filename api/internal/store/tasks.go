// Task store surface (FR-TASK-001/002): console_tasks state machine
// with SKIP LOCKED claiming for multi-replica safety.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Task struct {
	ID           string
	Type         string // cdr_export | rate_import
	Status       string // pending|running|succeeded|failed|cancelled
	CreatedBy    string
	TenantScope  string
	Request      []byte
	Progress     int
	ResultURI    string
	ErrorMessage string
	CreatedAt    time.Time
	StartedAt    *time.Time
	FinishedAt   *time.Time
}

// CreateTask inserts a pending task.
func (s *PGStore) CreateTask(ctx context.Context, t *Task) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO console_tasks (id, type, status, created_by, tenant_scope, request)
		VALUES ($1, $2, 'pending', $3, NULLIF($4,''), $5)`,
		t.ID, t.Type, t.CreatedBy, t.TenantScope, t.Request)
	return err
}

// ClaimNextTask atomically claims one pending task (SKIP LOCKED).
func (s *PGStore) ClaimNextTask(ctx context.Context) (*Task, error) {
	t := &Task{}
	var startedAt *time.Time
	err := s.pool.QueryRow(ctx, `
		UPDATE console_tasks SET status = 'running', started_at = now()
		WHERE id = (
			SELECT id FROM console_tasks
			WHERE status = 'pending'
			ORDER BY created_at
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id, type, status, COALESCE(tenant_scope,''), request, created_at, started_at`,
	).Scan(&t.ID, &t.Type, &t.Status, &t.TenantScope, &t.Request, &t.CreatedAt, &startedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t.StartedAt = startedAt
	return t, nil
}

func (s *PGStore) TaskRunning(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE console_tasks SET status='running' WHERE id=$1`, id)
	return err
}

func (s *PGStore) TaskProgress(ctx context.Context, id string, rows int) error {
	_, err := s.pool.Exec(ctx, `UPDATE console_tasks SET progress=$2 WHERE id=$1`, id, rows)
	return err
}

func (s *PGStore) TaskSucceeded(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE console_tasks SET status='succeeded', finished_at=now(), progress=100 WHERE id=$1`, id)
	return err
}

func (s *PGStore) TaskFailed(ctx context.Context, id, message string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE console_tasks SET status='failed', finished_at=now(), error_message=$2 WHERE id=$1`, id, message)
	return err
}

func (s *PGStore) TaskResult(ctx context.Context, id, resultURI string) error {
	_, err := s.pool.Exec(ctx, `UPDATE console_tasks SET result_uri=$2 WHERE id=$1`, id, resultURI)
	return err
}

// FailStaleRunningTasks marks 'running' tasks whose worker died (a
// crash or a deploy killed the process mid-task; SKIP-LOCKED claiming
// never looks at them again) as failed once they exceed the runtime
// limit. Age-gated so a live worker on another replica is never
// stepped on. Returns the rows failed.
func (s *PGStore) FailStaleRunningTasks(ctx context.Context, olderThan time.Duration) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE console_tasks
		   SET status = 'failed', finished_at = now(),
		       error_message = 'worker interrupted (process restarted or died mid-task)'
		 WHERE status = 'running'
		   AND started_at IS NOT NULL
		   AND started_at < now() - make_interval(secs => $1)`,
		int(olderThan.Seconds()))
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ListTasks returns the caller's tasks newest-first.
func (s *PGStore) ListTasks(ctx context.Context, userID string) ([]Task, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, type, status, COALESCE(tenant_scope,''), request, progress,
		       COALESCE(result_uri,''), COALESCE(error_message,''), created_at, started_at, finished_at
		FROM console_tasks
		WHERE created_by = $1
		ORDER BY created_at DESC
		LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Type, &t.Status, &t.TenantScope, &t.Request,
			&t.Progress, &t.ResultURI, &t.ErrorMessage, &t.CreatedAt, &t.StartedAt, &t.FinishedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// TaskByID returns one task (owner-checked by the handler).
func (s *PGStore) TaskByID(ctx context.Context, id string) (*Task, error) {
	t := &Task{}
	err := s.pool.QueryRow(ctx, `
		SELECT id, type, status, COALESCE(tenant_scope,''), request, progress,
		       COALESCE(result_uri,''), COALESCE(error_message,''), created_at, started_at, finished_at
		FROM console_tasks WHERE id = $1`, id).
		Scan(&t.ID, &t.Type, &t.Status, &t.TenantScope, &t.Request,
			&t.Progress, &t.ResultURI, &t.ErrorMessage, &t.CreatedAt, &t.StartedAt, &t.FinishedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}
