package handlers

import (
	"net/http"

	"hrms/backend/internal/httpapi"
)

// Health reports whether the service is up AND can reach its database. Uptime
// monitors and load balancers poll this endpoint: a 200 means "route traffic
// here", a 503 means "this instance is unhealthy, keep it out of rotation".
// Pinging the DB (not just returning 200 blindly) makes the check meaningful.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.pool.Ping(r.Context()); err != nil {
		httpapi.Error(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
