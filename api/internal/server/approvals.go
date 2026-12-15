// Console-domain ops extras: topup approvals, CRM notes, tickets (ADR-0002).
package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// ApprovalCreate: POST /api/v1/ops/approvals  {kind:"topup", account_id, delta, reason, note}
//
// delta is kept as the client's raw JSON literal end-to-end (create →
// jsonb payload → decide → core topup): routing the money amount
// through float64 reformats/truncates it, while core's contract is a
// 4-decimal fixed-point number. The float64 parse below VALIDATES
// only (finite, non-zero) — it is never re-serialized.
func (a *App) ApprovalCreate(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	var req struct {
		Kind      string          `json:"kind"`
		AccountID string          `json:"account_id"`
		Delta     json.RawMessage `json:"delta"`
		Reason    string          `json:"reason"`
		Note      string          `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil || req.AccountID == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "account_id required")
		return
	}
	if req.Kind == "" {
		req.Kind = "topup"
	}
	if req.Kind != "topup" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unsupported kind")
		return
	}
	var deltaF float64
	if len(req.Delta) == 0 || json.Unmarshal(req.Delta, &deltaF) != nil || deltaF == 0 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "non-zero delta required")
		return
	}
	// RawMessage values marshal back as the exact stored literals.
	payload, _ := json.Marshal(map[string]any{"delta": req.Delta, "reason": req.Reason})
	row := &store.Approval{
		ID: uuid.NewString(), Kind: req.Kind, RequestedBy: claims.Sub,
		ResourceType: "account", ResourceID: req.AccountID, Payload: payload, Note: req.Note,
	}
	if err := a.st.CreateApproval(r.Context(), row); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "create approval failed")
		return
	}
	a.audit.Log(r, audit.Entry{
		Action: "approval.create", ResourceType: "approval", ResourceID: row.ID, Success: true,
	})
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": row.ID, "status": "pending"})
}

func (a *App) ApprovalList(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	rows, err := a.st.ListApprovals(r.Context(), status, 50)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "list failed")
		return
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{
			"id": row.ID, "kind": row.Kind, "status": row.Status,
			"requested_by": row.RequestedBy, "decided_by": row.DecidedBy,
			"resource_type": row.ResourceType, "resource_id": row.ResourceID,
			"payload": json.RawMessage(row.Payload), "note": row.Note,
			"created_at": row.CreatedAt, "decided_at": row.DecidedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.CursorPage[map[string]any]{Items: items})
}

// ApprovalDecide: POST /api/v1/ops/approvals/{id}/decide {decision:"approved"|"rejected", note?}
func (a *App) ApprovalDecide(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	id := r.PathValue("id")
	var req struct {
		Decision string `json:"decision"`
		Note     string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Decision != "approved" && req.Decision != "rejected") {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "decision must be approved|rejected")
		return
	}
	row, err := a.st.GetApproval(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "approval not found")
		return
	}
	if err != nil || row.Status != "pending" {
		httpx.Error(w, http.StatusConflict, "CONFLICT", "approval not pending")
		return
	}

	if req.Decision == "approved" && row.Kind == "topup" {
		// Forward the payload's money fields as stored literals
		// (json.RawMessage): no float64 round trip. Legacy rows stored
		// {"delta":<number>} unmarshal into RawMessage unchanged — a
		// JSON number literal is captured verbatim, and PG's jsonb
		// keeps decimal scale exactly.
		var pay struct {
			Delta  json.RawMessage `json:"delta"`
			Reason json.RawMessage `json:"reason"`
		}
		if err := json.Unmarshal(row.Payload, &pay); err != nil || len(pay.Delta) == 0 {
			httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "approval payload unreadable")
			return
		}
		if len(pay.Reason) == 0 {
			pay.Reason = json.RawMessage(`""`) // legacy rows without a reason
		}
		body, _ := json.Marshal(map[string]any{"delta": pay.Delta, "reason": pay.Reason})
		idem := "approval-" + row.ID
		resp, coreErr := a.core.Do(r.Context(), http.MethodPost,
			"/v1/admin/accounts/"+row.ResourceID+"/topup", body,
			httpx.RequestIDFrom(r.Context()), idem, "")
		if resp == nil && coreErr != nil {
			httpx.CoreUnavailable(w, coreErr)
			return
		}
		if coreErr != nil {
			a.audit.Log(r, audit.Entry{
				Action: "approval.approve", ResourceType: "approval", ResourceID: id,
				Success: false, ErrorCode: coreErrCode(coreErr),
			})
			a.forward(w, resp, coreErr)
			return
		}
	}

	if err := a.st.DecideApproval(r.Context(), id, req.Decision, claims.Sub, req.Note); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "decide failed")
		return
	}
	a.audit.Log(r, audit.Entry{
		Action: "approval." + req.Decision, ResourceType: "approval", ResourceID: id, Success: true,
	})
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"id": id, "status": req.Decision})
}

func (a *App) AccountNoteList(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rows, err := a.st.ListAccountNotes(r.Context(), id, 50)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "list failed")
		return
	}
	items := make([]map[string]any, 0, len(rows))
	for _, n := range rows {
		items = append(items, map[string]any{
			"id": n.ID, "account_id": n.AccountID, "author_id": n.AuthorID,
			"body": n.Body, "created_at": n.CreatedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.CursorPage[map[string]any]{Items: items})
}

func (a *App) AccountNoteCreate(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	id := r.PathValue("id")
	var req struct {
		Body string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Body == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "body required")
		return
	}
	n := &store.AccountNote{AccountID: id, AuthorID: claims.Sub, Body: req.Body}
	if err := a.st.AddAccountNote(r.Context(), n); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "create failed")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": n.ID})
}

func (a *App) TicketList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rows, err := a.st.ListTickets(r.Context(), q.Get("status"), q.Get("account_id"), 50)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "list failed")
		return
	}
	items := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		items = append(items, map[string]any{
			"id": t.ID, "title": t.Title, "body": t.Body, "status": t.Status,
			"created_by": t.CreatedBy, "assignee_id": t.AssigneeID,
			"account_id": t.AccountID, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.CursorPage[map[string]any]{Items: items})
}

func (a *App) TicketCreate(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	var req struct {
		Title     string `json:"title"`
		Body      string `json:"body"`
		AccountID string `json:"account_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "title required")
		return
	}
	t := &store.Ticket{Title: req.Title, Body: req.Body, CreatedBy: claims.Sub, AccountID: req.AccountID}
	if err := a.st.CreateTicket(r.Context(), t); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "create failed")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": t.ID, "status": t.Status})
}

// Ticket status machine: open → in_progress → done → closed (with reopen).
var ticketTransitions = map[string]map[string]bool{
	"open":        {"in_progress": true, "closed": true},
	"in_progress": {"done": true, "open": true, "closed": true},
	"done":        {"closed": true, "in_progress": true},
	"closed":      {"open": true},
}

func (a *App) TicketUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Status == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "status required")
		return
	}
	cur, err := a.st.GetTicket(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "ticket not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "load failed")
		return
	}
	allowed := ticketTransitions[cur.Status]
	if allowed == nil || !allowed[req.Status] {
		httpx.Error(w, http.StatusConflict, "CONFLICT",
			"invalid transition "+cur.Status+" → "+req.Status)
		return
	}
	if err := a.st.UpdateTicketStatus(r.Context(), id, req.Status); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "update failed")
		return
	}
	a.audit.Log(r, audit.Entry{
		Action: "ticket.status", ResourceType: "ticket", ResourceID: id, Success: true,
	})
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"id": id, "status": req.Status})
}
