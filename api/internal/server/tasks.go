// Async task engine (FR-TASK-001/002, P1): console_tasks state
// machine + an in-process worker goroutine (tech-design M2 — same
// process, no queue framework). Workers pull with SKIP LOCKED so
// future multi-replica deployments stay safe.
package server

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// storeTask aliases the store type for brevity in this file.
type storeTask = store.Task

// taskRuntimeLimit bounds one task execution (runTask's context). A
// 'running' row older than this belongs to a dead worker.
const taskRuntimeLimit = 10 * time.Minute

// StartTasks launches the single in-process worker loop plus the
// daily housekeeping sweep (expired idempotency records + finished
// task files — data-model §7 requires both).
func (a *App) StartTasks() {
	a.taskDir = filepath.Join(os.TempDir(), "gvos-console-tasks")
	if err := os.MkdirAll(a.taskDir, 0o700); err != nil {
		log.Printf("task dir: %v", err)
	}
	// A crash or a deploy kills the process mid-task; its row stays
	// 'running' forever because SKIP-LOCKED claiming only looks at
	// 'pending'. Fail the orphans (age-gated, so a live peer replica's
	// in-flight task is never touched) at boot and on every sweep.
	a.failStaleRunningTasks()
	go a.taskLoop()
	go a.housekeepingLoop()
}

func (a *App) failStaleRunningTasks() {
	if n, err := a.st.FailStaleRunningTasks(context.Background(), taskRuntimeLimit); err != nil {
		log.Printf("fail stale running tasks: %v", err)
	} else if n > 0 {
		log.Printf("tasks: failed %d running rows abandoned by a dead worker", n)
	}
}

// housekeepingLoop: once an hour is plenty at MVP volumes (idem rows
// only age out after 24h; task files after 7 days).
func (a *App) housekeepingLoop() {
	t := time.NewTicker(1 * time.Hour)
	defer t.Stop()
	for range t.C {
		a.housekeep()
	}
}

func (a *App) housekeep() {
	if n, err := a.st.DeleteExpiredIdem(context.Background()); err != nil {
		log.Printf("housekeep idem: %v", err)
	} else if n > 0 {
		log.Printf("housekeep: purged %d expired idempotency records", n)
	}
	if n, err := a.st.DeleteStaleTasks(context.Background(), 7*24*time.Hour); err != nil {
		log.Printf("housekeep tasks: %v", err)
	} else if n > 0 {
		log.Printf("housekeep: purged %d stale tasks", n)
	}
	// Orphaned 'running' rows also age out here, not only at boot: a
	// worker can die without the whole process restarting (panic
	// recovery, OOM-kill of a thread), and long-lived replicas would
	// otherwise never revisit them.
	a.failStaleRunningTasks()
	// Files on disk follow the DB rows (best effort).
	if entries, err := os.ReadDir(a.taskDir); err == nil {
		cutoff := time.Now().Add(-7 * 24 * time.Hour)
		for _, e := range entries {
			info, err := e.Info()
			if err != nil || info.IsDir() {
				continue
			}
			if info.ModTime().Before(cutoff) {
				_ = os.Remove(filepath.Join(a.taskDir, e.Name()))
			}
		}
	}
}

func (a *App) taskLoop() {
	for {
		task, err := a.st.ClaimNextTask(context.Background())
		if err != nil || task == nil {
			time.Sleep(2 * time.Second) // idle poll (PG SKIP LOCKED found nothing)
			continue
		}
		a.runTask(task)
	}
}

func (a *App) runTask(t *storeTask) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	_ = a.st.TaskRunning(ctx, t.ID)
	err := a.executeTask(ctx, t)
	if err != nil {
		_ = a.st.TaskFailed(ctx, t.ID, err.Error())
		return
	}
	_ = a.st.TaskSucceeded(ctx, t.ID)
}

func (a *App) executeTask(ctx context.Context, t *storeTask) error {
	switch t.Type {
	case "cdr_export":
		return a.taskCdrExport(ctx, t)
	case "rate_import":
		return a.taskRateImport(ctx, t)
	case "account_import":
		return a.taskAccountImport(ctx, t)
	default:
		return fmt.Errorf("unknown task type %s", t.Type)
	}
}

// taskCdrExport (FR-TASK-001): page through core /v1/admin/cdrs,
// stream rows to a CSV file, update progress per page.
func (a *App) taskCdrExport(ctx context.Context, t *storeTask) (err error) {
	var req struct {
		Cursor string `json:"cursor"`
		Limit  int    `json:"limit"`
	}
	_ = json.Unmarshal(t.Request, &req)
	if req.Limit <= 0 || req.Limit > 500 {
		req.Limit = 500
	}

	f, err := os.CreateTemp(a.taskDir, "cdr-*.csv")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	defer func() {
		// Best-effort cleanup; after a successful rename this is a no-op
		// (file moved) and Close on a moved handle is idempotent-safe
		// only once — guard with a closed flag. On ANY error path the
		// temp file is garbage: the download is served from the renamed
		// final file only, and the hourly sweep's 7-day horizon used to
		// be the only thing reclaiming mid-export failures.
		if f != nil {
			_ = f.Close()
		}
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()

	w := csv.NewWriter(f)
	cursor := req.Cursor
	total := 0
	for {
		resp, err := a.core.GetJSON(ctx,
			fmt.Sprintf("/v1/admin/cdrs?cursor=%s&limit=%d", cursor, req.Limit),
			httpx.RequestIDFrom(ctx))
		if err != nil {
			return fmt.Errorf("core cdr page: %w", err)
		}
		var page struct {
			Items      []map[string]any `json:"items"`
			NextCursor string           `json:"next_cursor"`
		}
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			return err
		}
		if total == 0 {
			// header from first page keys, stable order
			if len(page.Items) > 0 {
				keys := orderedKeys(page.Items[0])
				_ = w.Write(keys)
			}
		}
		for _, item := range page.Items {
			keys := orderedKeys(item)
			row := make([]string, 0, len(keys))
			for _, k := range keys {
				row = append(row, fmtCSV(item[k]))
			}
			if err := w.Write(row); err != nil {
				return err
			}
			total++
		}
		// Progress as a percentage is unknowable mid-stream (cursor
		// pagination has no total); rows-so-far is the honest metric.
		_ = a.st.TaskProgress(ctx, t.ID, total)

		if page.NextCursor == "" || len(page.Items) == 0 {
			break
		}
		cursor = page.NextCursor
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	// Windows: the file must be closed before rename.
	if err := f.Close(); err != nil {
		return err
	}
	f = nil // defer guard: already closed

	// Move to the stable per-task filename.
	final := filepath.Join(a.taskDir, t.ID+".csv")
	if err := os.Rename(tmpName, final); err != nil {
		return err
	}
	return a.st.TaskResult(ctx, t.ID, "/api/v1/tasks/"+t.ID+"/download")
}

// taskRateImport (FR-TASK-002): rows were already validated at
// submit; here each row is PUT to core rates with idempotency.
func (a *App) taskRateImport(ctx context.Context, t *storeTask) error {
	var req struct {
		Rates []map[string]any `json:"rates"`
	}
	if err := json.Unmarshal(t.Request, &req); err != nil {
		return err
	}
	body, _ := json.Marshal(req.Rates)
	resp, err := a.core.Do(ctx, "PUT", "/v1/admin/rates", body,
		httpx.RequestIDFrom(ctx), "task-"+t.ID, "")
	if err != nil {
		return fmt.Errorf("core rates put: %s", coreErrCode(err))
	}
	if resp.Status >= 300 {
		return fmt.Errorf("core rejected rates import: %d", resp.Status)
	}
	return nil
}

// taskAccountImport creates accounts one-by-one via core admin API.
func (a *App) taskAccountImport(ctx context.Context, t *storeTask) error {
	var req struct {
		Accounts []map[string]any `json:"accounts"`
	}
	if err := json.Unmarshal(t.Request, &req); err != nil {
		return err
	}
	for i, acc := range req.Accounts {
		body, _ := json.Marshal(acc)
		idem := fmt.Sprintf("task-%s-%d", t.ID, i)
		resp, err := a.core.Do(ctx, "POST", "/v1/admin/accounts", body,
			httpx.RequestIDFrom(ctx), idem, "")
		if err != nil {
			return fmt.Errorf("account row %d: %s", i+1, coreErrCode(err))
		}
		if resp != nil && resp.Status >= 300 {
			return fmt.Errorf("account row %d rejected: %d", i+1, resp.Status)
		}
		_ = a.st.TaskProgress(ctx, t.ID, i+1)
	}
	return nil
}

func orderedKeys(m map[string]any) []string {
	// Deterministic-ish order: keys sorted.
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// small maps; simple sort
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}

func fmtCSV(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprint(x)
	}
}
