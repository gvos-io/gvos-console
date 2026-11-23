// Package httpx: the unified JSON / error envelope (FR-PLAT-002, data-structures §3).
// Shape mirrors core api-conventions: {"error":{"code","message"}}.
package httpx

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
)

type ErrorBody struct {
	Error struct {
		Code    string         `json:"code"`
		Message string         `json:"message"`
		Details map[string]any `json:"details,omitempty"`
	} `json:"error"`
}

// CursorPage is the shared page envelope (core conventions §4).
type CursorPage[T any] struct {
	Items      []T    `json:"items"`
	NextCursor string `json:"next_cursor"` // empty = end
}

// WriteJSON is the single place responses serialize from.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error writes the console error envelope. Codes align with
// data-structures §3.1 plus core pass-through codes.
func Error(w http.ResponseWriter, status int, code, message string) {
	var b ErrorBody
	b.Error.Code = code
	b.Error.Message = message
	WriteJSON(w, status, b)
}

// ErrorD is Error with a details map.
func ErrorD(w http.ResponseWriter, status int, code, message string, details map[string]any) {
	var b ErrorBody
	b.Error.Code = code
	b.Error.Message = message
	b.Error.Details = details
	WriteJSON(w, status, b)
}

// CoreUnavailable maps transport failures against core to 503
// CORE_UNAVAILABLE (FR-PLAT-002).
func CoreUnavailable(w http.ResponseWriter, err error) {
	msg := "gvos-core unreachable"
	var nerr net.Error
	if errors.As(err, &nerr) && nerr.Timeout() {
		msg = "gvos-core timeout"
	}
	Error(w, http.StatusServiceUnavailable, "CORE_UNAVAILABLE", msg)
}
