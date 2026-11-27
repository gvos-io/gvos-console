// Forced teardown (FR-TEAR-001): transitional path while core lacks
// POST /v1/admin/calls/{id}/teardown. Prefer core HTTP when present;
// otherwise publish gvos.call.teardown over NATS (payload {call_id,reason})
// from the BFF — never from the browser.
package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/nats-io/nats.go"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

const subjectCallTeardown = "gvos.call.teardown"

// TeardownCall handles POST /api/v1/ops/calls/{call_id}/teardown.
func (a *App) TeardownCall(w http.ResponseWriter, r *http.Request) {
	callID := strings.TrimSpace(r.PathValue("call_id"))
	if callID == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "call_id required")
		return
	}

	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(body, &req)
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "ops-console"
	}

	rid := httpx.RequestIDFrom(r.Context())
	corePath := fmt.Sprintf("/v1/admin/calls/%s/teardown", callID)
	payload, _ := json.Marshal(map[string]string{"reason": reason})

	// 1) Prefer core admin HTTP when the control plane exposes it.
	resp, coreErr := a.core.Do(r.Context(), http.MethodPost, corePath, payload, rid, "", "")
	if coreErr == nil && resp != nil && resp.Status < 500 {
		ok := resp.Status >= 200 && resp.Status < 300
		a.audit.Log(r, audit.Entry{
			Action: "call.teardown", ResourceType: "call", ResourceID: callID,
			Success: ok, ErrorCode: "",
			PayloadDigest: audit.Digest(payload),
		})
		a.forward(w, resp, nil)
		return
	}
	if resp != nil && resp.Status != http.StatusNotFound {
		// Unexpected core business/transport shape — forward.
		a.audit.Log(r, audit.Entry{
			Action: "call.teardown", ResourceType: "call", ResourceID: callID,
			Success: false, ErrorCode: coreErrCode(coreErr),
			PayloadDigest: audit.Digest(payload),
		})
		a.forward(w, resp, coreErr)
		return
	}

	// 2) Transitional: publish via NATS (console BFF only).
	if err := a.publishTeardown(callID, reason); err != nil {
		a.audit.Log(r, audit.Entry{
			Action: "call.teardown", ResourceType: "call", ResourceID: callID,
			Success: false, ErrorCode: "TEARDOWN_UNAVAILABLE",
			PayloadDigest: audit.Digest(payload),
		})
		httpx.Error(w, http.StatusServiceUnavailable, "TEARDOWN_UNAVAILABLE",
			"core has no admin teardown HTTP and NATS publish is unavailable: "+err.Error())
		return
	}

	a.audit.Log(r, audit.Entry{
		Action: "call.teardown", ResourceType: "call", ResourceID: callID,
		Success: true, PayloadDigest: audit.Digest(payload),
	})
	httpx.WriteJSON(w, http.StatusAccepted, map[string]any{
		"call_id": callID,
		"reason":  reason,
		"via":     "nats",
		"subject": subjectCallTeardown,
	})
}

func (a *App) publishTeardown(callID, reason string) error {
	nc, err := a.natsForPublish()
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]string{"call_id": callID, "reason": reason})
	if err != nil {
		return err
	}
	return nc.Publish(subjectCallTeardown, body)
}

// natsForPublish reuses the realtime connection when present; otherwise
// opens a short-lived connection from CONSOLE_NATS_URL.
func (a *App) natsForPublish() (*nats.Conn, error) {
	if a.natsConn != nil && a.natsConn.IsConnected() {
		return a.natsConn, nil
	}
	if a.cfg.NATSURL == "" {
		return nil, fmt.Errorf("CONSOLE_NATS_URL not configured")
	}
	nc, err := nats.Connect(a.cfg.NATSURL,
		nats.Name("gvos-console-teardown"),
		nats.MaxReconnects(3))
	if err != nil {
		return nil, err
	}
	// Keep for subsequent publishes / realtime reuse.
	a.natsConn = nc
	return nc, nil
}
