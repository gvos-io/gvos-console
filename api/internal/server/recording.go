// Recording proxy (FR-REC-002): BFF streams core /v1/recording/*
// to the browser with the console JWT — the core key never leaves
// the server. Content-Type passes through; bytes stream (no full
// buffering, so long recordings stay memory-flat).
package server

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

// RecordingList proxies GET /v1/recording/{call_id} (track list).
func (a *App) RecordingList(w http.ResponseWriter, r *http.Request) {
	callID := r.PathValue("call_id")
	if callID == "" || strings.Contains(callID, "/") {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "call_id required")
		return
	}
	resp, err := a.core.GetJSON(r.Context(),
		fmt.Sprintf("/v1/recording/%s", callID), httpx.RequestIDFrom(r.Context()))
	a.forward(w, resp, err)
}

// RecordingPlay streams GET /v1/recording/{call_id}/{track} (audio).
func (a *App) RecordingPlay(w http.ResponseWriter, r *http.Request) {
	callID := r.PathValue("call_id")
	track := r.PathValue("track")
	if callID == "" || track == "" || strings.ContainsAny(callID+track, "/") {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "call_id and track required")
		return
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet,
		a.core.BaseURL()+fmt.Sprintf("/v1/recording/%s/%s", callID, track), nil)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "request build failed")
		return
	}
	req.Header.Set("Authorization", "Bearer "+a.core.APIKey())
	req.Header.Set("X-Request-Id", httpx.RequestIDFrom(r.Context()))

	resp, err := a.core.HTTPClient().Do(req)
	if err != nil {
		httpx.CoreUnavailable(w, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Non-200 from core: pass the status + JSON body if any.
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(io.Discard, resp.Body)
		httpx.Error(w, resp.StatusCode, "CORE_ERROR", "recording fetch failed")
		return
	}

	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	if cl := resp.Header.Get("Content-Length"); cl != "" {
		w.Header().Set("Content-Length", cl)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, resp.Body)
}
