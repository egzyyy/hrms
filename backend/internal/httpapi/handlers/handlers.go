package handlers

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"hrms/backend/internal/db"
	"hrms/backend/internal/httpapi"
)

const tokenTTL = 24 * time.Hour

type Handlers struct {
	q      *db.Queries
	pool   *pgxpool.Pool
	secret string
	tz     *time.Location
}

func New(pool *pgxpool.Pool, secret string, tz *time.Location) *Handlers {
	return &Handlers{q: db.New(pool), pool: pool, secret: secret, tz: tz}
}

// today returns the current calendar date (in the configured tz) as a
// UTC-midnight time, matching how date columns are stored.
func (h *Handlers) today() time.Time {
	n := time.Now().In(h.tz)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// nowHM is the current wall-clock time as "HH:MM" in the configured tz.
func (h *Handlers) nowHM() string {
	return time.Now().In(h.tz).Format("15:04")
}

// callerEmployeeID parses the employee UUID carried in the JWT. The value
// originates from a token we signed, so a parse failure is a server bug.
func callerEmployeeID(r *http.Request) (uuid.UUID, bool) {
	c, ok := httpapi.CallerFrom(r.Context())
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(c.EmployeeID)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}
