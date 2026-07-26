package handlers

import (
	"time"

	"hrms/backend/internal/db"
)

const tokenTTL = 24 * time.Hour

type Handlers struct {
	q      *db.Queries
	secret string
}

func New(q *db.Queries, secret string) *Handlers {
	return &Handlers{q: q, secret: secret}
}
