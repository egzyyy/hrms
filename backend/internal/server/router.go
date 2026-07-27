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

func NewRouter(pool *pgxpool.Pool, secret string, tz *time.Location) *chi.Mux {
	h := handlers.New(pool, secret, tz)

	r := chi.NewRouter()
	// Allow the browser SPA (different origin/port) to call the API. Auth is via
	// Bearer token, not cookies, so a permissive origin is safe for this demo.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Use(chimw.Logger, chimw.Recoverer)

	r.Get("/health", h.Health)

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
		})
	})
	return r
}
