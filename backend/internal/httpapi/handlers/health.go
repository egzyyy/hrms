package handlers

import (
	"net/http"

	"hrms/backend/internal/httpapi"
)

// Health reports service liveness and database connectivity.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.pool.Ping(r.Context()); err != nil {
		httpapi.Error(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
