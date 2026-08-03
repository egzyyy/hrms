// Package httpapi holds the HTTP building blocks shared by all handlers:
// response helpers, authentication middleware, and the Caller identity type.
package httpapi

import (
	"encoding/json"
	"net/http"
)

// JSON writes v to the response as JSON with the given HTTP status code. Every
// handler uses this so responses are consistent. The order matters: set the
// Content-Type header, then the status code, then the body — once the body is
// written the status can no longer be changed.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// Encode failures here are unrecoverable (the header/status are already
	// sent), so the error is intentionally ignored.
	_ = json.NewEncoder(w).Encode(v)
}

// Error writes a standard JSON error response, e.g. {"error":"not found"}. Using
// one shape for every error keeps the front-end's error handling simple.
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}
