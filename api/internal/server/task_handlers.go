// Task handlers: create/list/download (FR-TASK-001) and CSV rate
// import with validate→preview→confirm (FR-TASK-002).
package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
)

// TaskCreate: POST /api/v1/tasks {"type":"cdr_export"|"rate_import", ...}
func (a *App) TaskCreate(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	var req struct {
		Type   string          `json:"type"`
		Cursor string          `json:"cursor,omitempty"`
		Limit  int             `json:"limit,omitempty"`
		Raw    json.RawMessage `json:"-"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}
	if err := json.Unmarshal(body, &req); err != nil || req.Type == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "type required")
		return
	}

	// Gate the write-side types by permission.
	switch req.Type {
	case "cdr_export":
		if !hasPermCode(claims.Perms, "ops.cdr.read") {
			httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "ops.cdr.read required")
			return
		}
	case "rate_import":
		if !hasPermCode(claims.Perms, "ops.rates.write") {
			httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "ops.rates.write required")
			return
		}
	case "account_import":
		if !hasPermCode(claims.Perms, "ops.accounts.write") {
			httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "ops.accounts.write required")
			return
		}
	default:
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unknown task type")
		return
	}

	// import tasks: validated rows from preview; export: cursor/limit.
	taskRequest := body
	switch req.Type {
	case "rate_import":
		var shape struct {
			Rates []map[string]any `json:"rates"`
		}
		if err := json.Unmarshal(body, &shape); err != nil || len(shape.Rates) == 0 {
			httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "rates[] required (use the preview step first)")
			return
		}
		taskRequest, _ = json.Marshal(map[string]any{"rates": shape.Rates})
	case "account_import":
		var shape struct {
			Accounts []map[string]any `json:"accounts"`
		}
		if err := json.Unmarshal(body, &shape); err != nil || len(shape.Accounts) == 0 {
			httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "accounts[] required (use the preview step first)")
			return
		}
		taskRequest, _ = json.Marshal(map[string]any{"accounts": shape.Accounts})
	default:
		taskRequest, _ = json.Marshal(map[string]any{"cursor": req.Cursor, "limit": req.Limit})
	}

	task := &storeTask{
		ID: uuid.NewString(), Type: req.Type, CreatedBy: claims.Sub,
		TenantScope: claims.TenantID, Request: taskRequest,
	}
	if err := a.st.CreateTask(r.Context(), task); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "task create failed")
		return
	}
	a.audit.Log(r, audit.Entry{
		Action: "task.create", ResourceType: "task", ResourceID: task.ID, Success: true,
	})
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": task.ID, "type": task.Type, "status": "pending"})
}

// TaskList: GET /api/v1/tasks — own tasks only.
func (a *App) TaskList(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	tasks, err := a.st.ListTasks(r.Context(), claims.Sub)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "task list failed")
		return
	}
	items := make([]map[string]any, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, map[string]any{
			"id": t.ID, "type": t.Type, "status": t.Status, "progress": t.Progress,
			"result_uri": t.ResultURI, "error_message": t.ErrorMessage,
			"created_at": t.CreatedAt, "finished_at": t.FinishedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.CursorPage[map[string]any]{Items: items})
}

// TaskDownload: GET /api/v1/tasks/{id}/download — owner-checked file.
func (a *App) TaskDownload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !isUUID(id) {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "bad task id")
		return
	}
	claims := rbac.ClaimsFrom(r)
	t, err := a.st.TaskByID(r.Context(), id)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "no such task")
		return
	}
	if t.CreatedBy != claims.Sub && !hasPermCode(claims.Perms, "*") {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "not your task")
		return
	}
	if t.Status != "succeeded" || t.ResultURI == "" {
		httpx.Error(w, http.StatusConflict, "CONFLICT", "task not finished or has no result")
		return
	}
	path := filepath.Join(a.taskDir, id+".csv")
	f, err := os.Open(path)
	if err != nil {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "result file expired")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+id+`.csv"`)
	_, _ = io.Copy(w, f)
}

// isUUID rejects traversal payloads before any filesystem use.
func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
			continue
		}
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// RateImportPreview: POST /api/v1/tasks/rate-import/preview
// (multipart or raw CSV) — parse + validate rows, report problems,
// never touch core. The confirmed set comes back on TaskCreate.
func (a *App) RateImportPreview(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}
	// Accept either raw CSV text or JSON {"csv": "..."}.
	var csvText string
	var wrapper struct {
		CSV string `json:"csv"`
	}
	if json.Unmarshal(body, &wrapper) == nil && wrapper.CSV != "" {
		csvText = wrapper.CSV
	} else {
		csvText = string(body)
	}

	// Row-wise reading: ragged lines become per-line problems, not a
	// whole-file rejection (csv strict FieldsPerRecord would 400 on
	// any bad row — the preview's job is to REPORT those rows).
	reader := csv.NewReader(strings.NewReader(csvText))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1 // variable-width tolerated here
	rows, err := reader.ReadAll()
	if err != nil || len(rows) == 0 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid CSV")
		return
	}

	// Header: prefix,price,init_dur,step_dur (case-insensitive).
	header := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		header[i] = strings.ToLower(strings.TrimSpace(h))
	}
	col := func(name string) int {
		for i, h := range header {
			if h == name {
				return i
			}
		}
		return -1
	}
	need := []string{"prefix", "price"}
	for _, n := range need {
		if col(n) < 0 {
			httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "CSV header must contain "+n)
			return
		}
	}

	type problem struct {
		Line int    `json:"line"`
		Why  string `json:"why"`
	}
	valid := []map[string]any{}
	problems := []problem{}
	for i, row := range rows[1:] {
		lineNo := i + 2 // 1-based incl. header
		if len(row) < len(header) {
			problems = append(problems, problem{lineNo, "column count mismatch"})
			continue
		}
		prefix := strings.TrimSpace(row[col("prefix")])
		price := strings.TrimSpace(row[col("price")])
		if prefix == "" {
			problems = append(problems, problem{lineNo, "empty prefix"})
			continue
		}
		var priceF float64
		if _, err := parsePrice(price, &priceF); err != nil {
			problems = append(problems, problem{lineNo, "bad price: " + price})
			continue
		}
		entry := map[string]any{"prefix": prefix, "price": priceF}
		if c := col("init_dur"); c >= 0 {
			entry["init_dur"] = atoiOr(row[c], 60)
		}
		if c := col("step_dur"); c >= 0 {
			entry["step_dur"] = atoiOr(row[c], 6)
		}
		valid = append(valid, entry)
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"total_rows": len(rows) - 1,
		"valid":      valid,
		"problems":   problems,
	})
}

func atoiOr(s string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n > 0 {
		return n
	}
	return def
}

// parsePrice accepts a plain decimal like "0.06" (strconv does the
// grammar; empty and malformed are errors). ParseFloat also accepts
// "NaN"/"Inf"/hex-float spellings, and a price is never negative —
// both used to sail through the preview into the import payload, and
// NaN in particular serializes to invalid JSON, killing the whole
// task at the core boundary instead of the offending row here.
func parsePrice(s string, out *float64) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("price %q is not a finite number", s)
	}
	if v < 0 {
		return 0, fmt.Errorf("price must be >= 0, got %v", v)
	}
	*out = v
	return v, nil
}

func hasPermCode(perms []string, want string) bool {
	for _, p := range perms {
		if p == want || p == "*" {
			return true
		}
	}
	return false
}

// AccountImportPreview: POST /api/v1/tasks/account-import/preview
// CSV header: name,username[,parent_id,rate_group,credit]
func (a *App) AccountImportPreview(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}
	var csvText string
	var wrapper struct {
		CSV string `json:"csv"`
	}
	if json.Unmarshal(body, &wrapper) == nil && wrapper.CSV != "" {
		csvText = wrapper.CSV
	} else {
		csvText = string(body)
	}
	reader := csv.NewReader(strings.NewReader(csvText))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil || len(rows) == 0 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid CSV")
		return
	}
	header := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		header[i] = strings.ToLower(strings.TrimSpace(h))
	}
	col := func(name string) int {
		for i, h := range header {
			if h == name {
				return i
			}
		}
		return -1
	}
	if col("name") < 0 || col("username") < 0 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "CSV header must contain name,username")
		return
	}
	type problem struct {
		Line int    `json:"line"`
		Why  string `json:"why"`
	}
	valid := []map[string]any{}
	problems := []problem{}
	for i, row := range rows[1:] {
		lineNo := i + 2
		if len(row) < 2 {
			problems = append(problems, problem{lineNo, "column count mismatch"})
			continue
		}
		name := strings.TrimSpace(row[col("name")])
		user := strings.TrimSpace(row[col("username")])
		if name == "" || user == "" {
			problems = append(problems, problem{lineNo, "name and username required"})
			continue
		}
		entry := map[string]any{"name": name, "username": user}
		if c := col("parent_id"); c >= 0 && c < len(row) && strings.TrimSpace(row[c]) != "" {
			entry["parent_id"] = strings.TrimSpace(row[c])
		}
		if c := col("rate_group"); c >= 0 && c < len(row) && strings.TrimSpace(row[c]) != "" {
			entry["rate_group"] = strings.TrimSpace(row[c])
		}
		if c := col("credit"); c >= 0 && c < len(row) && strings.TrimSpace(row[c]) != "" {
			var credit float64
			if _, err := parsePrice(row[c], &credit); err != nil {
				problems = append(problems, problem{lineNo, "bad credit"})
				continue
			}
			entry["credit"] = credit
		}
		valid = append(valid, entry)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"total_rows": len(rows) - 1,
		"valid":      valid,
		"problems":   problems,
	})
}
