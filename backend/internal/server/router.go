// Package server wires the whole HTTP API together: it builds the router that
// maps each URL + method to a handler and stacks the right middleware in front.
// This file is the single place to see every route the backend exposes.
package server

import (
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"hrms/backend/internal/httpapi"
	"hrms/backend/internal/httpapi/handlers"
)

// NewRouter builds and returns the fully-wired HTTP router. It receives the
// shared dependencies (the DB pool, the JWT signing secret, and the app
// timezone), hands them to the handlers, and registers every route.
//
// Reading tips for maintainers:
//   - Routes are grouped by feature (Employees, Leave, Attendance, ...).
//   - `r.Use(...)` applies middleware to everything below it.
//   - `r.With(mw).Get(...)` applies middleware to that one route only.
//   - Most routes live inside the RequireAuth group, so they need a valid login
//     token; `/health` and `/auth/login` are the public exceptions.
//   - RequireRole("admin") etc. restrict a route to specific roles. Where access
//     depends on WHICH row is requested, the check is done inside the handler
//     instead (noted with an inline comment on those routes).
func NewRouter(pool *pgxpool.Pool, secret string, tz *time.Location, anthropicKey string) *chi.Mux {
	h := handlers.New(pool, secret, tz, anthropicKey)

	r := chi.NewRouter()
	// Allow the browser SPA (different origin/port) to call the API. Auth is via
	// Bearer token, not cookies, so a permissive origin is safe for this demo.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	// Logger writes a line per request; Recoverer catches panics in a handler
	// and turns them into a 500 instead of crashing the whole server.
	r.Use(chimw.Logger, chimw.Recoverer)

	// Public: a health check for load balancers / uptime monitors. No auth.
	r.Get("/health", h.Health)

	r.Route("/api", func(r chi.Router) {
		// Public: logging in is how you GET a token, so it can't require one.
		r.Post("/auth/login", h.Login)

		// Everything in this group is protected: RequireAuth runs first and
		// rejects any request without a valid token before the handler runs.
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

			// Attendance — self
			r.Get("/me/attendance/today", h.MyAttendanceToday)
			r.Post("/me/attendance/check-in", h.CheckIn)
			r.Post("/me/attendance/check-out", h.CheckOut)
			r.Get("/me/attendance/month", h.MyMonth)
			// Attendance — admin / manager
			r.With(httpapi.RequireRole("admin")).Get("/attendance/today", h.ListAttendanceToday)
			r.With(httpapi.RequireRole("manager", "admin")).Get("/attendance/team", h.ListAttendanceForTeam)

			// Payroll — admin
			r.With(httpapi.RequireRole("admin")).Get("/payroll/draft", h.PayrollDraft)
			r.With(httpapi.RequireRole("admin")).Get("/payroll", h.PayrollHistory)
			r.With(httpapi.RequireRole("admin")).Post("/payroll/run", h.RunPayroll)
			r.Get("/me/payslips", h.MyPayslips)

			// Onboarding
			r.With(httpapi.RequireRole("admin")).Get("/onboarding", h.NewHires)
			r.Get("/employees/{id}/onboarding", h.TasksFor) // admin/self checked in handler
			r.Post("/onboarding/tasks/{id}/toggle", h.ToggleTask)

			// Reviews
			r.With(httpapi.RequireRole("manager", "admin")).Get("/reviews/reviewer", h.ListForReviewer)
			r.With(httpapi.RequireRole("manager", "admin")).Post("/reviews", h.CreateReview)
			r.Get("/employees/{id}/reviews", h.ReviewsForEmployee) // admin/manager/self in handler
			r.Post("/reviews/{id}/acknowledge", h.AcknowledgeReview)

			// Performance — admin
			r.With(httpapi.RequireRole("admin")).Get("/performance", h.ListPerformance)
			r.With(httpapi.RequireRole("admin")).Get("/performance/{id}", h.GetPerformance)

			// Dashboards
			r.With(httpapi.RequireRole("admin")).Get("/dashboard/admin", h.AdminDashboard)
			r.Get("/me/dashboard", h.SelfDashboard)

			// Notifications
			r.Get("/me/notifications", h.Notifications)

			// AI assistant — answers natural-language questions by calling the
			// same DB queries the rest of the API uses (function calling). The
			// handler enforces per-tool access based on the caller's role.
			r.Post("/ai/ask", h.AIAsk)
		})
	})
	return r
}
