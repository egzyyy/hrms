package server

import (
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"hrms/backend/internal/db"
	"hrms/backend/internal/httpapi"
	"hrms/backend/internal/httpapi/handlers"
)

func NewRouter(pool *pgxpool.Pool, secret string) *chi.Mux {
	q := db.New(pool)
	h := handlers.New(q, secret)

	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", h.Login)

		r.Group(func(r chi.Router) {
			r.Use(httpapi.RequireAuth(secret))
			r.With(httpapi.RequireRole("admin")).Get("/employees", h.ListEmployees)
			r.With(httpapi.RequireRole("admin")).Post("/employees", h.CreateEmployee)
			r.Get("/employees/{id}", h.GetEmployee) // RBAC inside handler
			r.With(httpapi.RequireRole("admin")).Patch("/employees/{id}", h.UpdateEmployee)
			r.With(httpapi.RequireRole("admin")).Post("/employees/{id}/deactivate", h.DeactivateEmployee)
		})
	})
	return r
}
