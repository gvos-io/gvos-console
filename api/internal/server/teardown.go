// Forced teardown (FR-TEAR-001): proxied to core
// POST /v1/admin/calls/{call_id}/teardown, which the control plane
// exposes (gvos-core internal/api/server.go). The old NATS fallback
// (gvos.call.teardown publish) is gone: core's HTTP route made it
// unreachable, and publishing billing/command subjects from the BFF
// violates the realtime.go hard rule ("console NEVER publishes
// billing commands"). HTTP failure is reported as an error.
package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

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

	resp, coreErr := a.core.Do(r.Context(), http.MethodPost, corePath, payload, rid, "", "")
	if resp == nil {
		// Transport failure — core unreachable; nothing to forward.
		a.audit.Log(r, audit.Entry{
			Action: "call.teardown", ResourceType: "call", ResourceID: callID,
			Success: false, ErrorCode: coreErrCode(coreErr),
			PayloadDigest: audit.Digest(payload),
		})
		httpx.CoreUnavailable(w, coreErr)
		return
	}
	ok := resp.Status >= 200 && resp.Status < 300
	errCode := ""
	if !ok {
		errCode = coreErrCode(coreErr)
	}
	a.audit.Log(r, audit.Entry{
		Action: "call.teardown", ResourceType: "call", ResourceID: callID,
		Success: ok, ErrorCode: errCode,
		PayloadDigest: audit.Digest(payload),
	})
	a.forward(w, resp, coreErr)
}
