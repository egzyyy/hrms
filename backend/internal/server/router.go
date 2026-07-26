package server

import (
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"hrms/backend/internal/httpapi"
	"hrms/backend/internal/httpapi/handlers"
)

func NewRouter(pool *pgxpool.Pool, secret string, tz *time.Location) *chi.Mux {
	h := handlers.New(pool, secret, tz)

	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", h.Login)

		r.Group(func(r chi.Router) {
			r.Use(httpapi.RequireAuth(secret))

			// Employees
			r.With(httpapi.RequireRole("admin")).Get("/employees", h.ListEmployees)
			r.With(httpapi.RequireRole("admin")).Post("/employees", h.CreateEmployee)
			r.Get("/employees/{id}", h.GetEmployee) // RBAC inside handler
			r.With(httpapi.RequireRole("admin")).Patch("/employees/{id}", h.UpdateEmployee)
			r.With(httpapi.RequireRole("admin")).Post("/employees/{id}/deactivate", h.DeactivateEmployee)

			// Team (manager scope; id from JWT)
			r.With(httpapi.RequireRole("manager", "admin")).Get("/team", h.TeamMembers)

			// Leave — self
			r.Get("/me/leave", h.MyLeaveRequests)
			r.Get("/me/leave/balances", h.MyLeaveBalances)
			r.Post("/leave", h.RequestLeave)
			r.Delete("/leave/{id}", h.CancelLeave)
			// Leave — approver (manager scope; id from JWT)
			r.With(httpapi.RequireRole("manager", "admin")).Get("/leave/approver", h.ListForApprover)
			r.With(httpapi.RequireRole("manager", "admin")).Get("/leave/team", h.TeamRequests)
			r.Post("/leave/{id}/approve", h.ApproveLeave) // ownership checked in handler
			r.Post("/leave/{id}/reject", h.RejectLeave)   // ownership checked in handler
			// Leave — admin
			r.With(httpapi.RequireRole("admin")).Get("/leave", h.ListAllLeave)

			// Policies
			r.Get("/policies", h.ListPolicies)
			r.With(httpapi.RequireRole("admin")).Patch("/policies/{type}", h.UpdatePolicy)
		})
	})
	return r
}
