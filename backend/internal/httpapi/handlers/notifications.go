package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

// Notifications handles GET /me/notifications. Alerts are COMPUTED from current
// data on each request (pending leave, unfinished onboarding, reviews due...)
// rather than stored in a table — simpler, and always up to date. What you get
// depends on your role, so we branch to a role-specific builder.
//
// The human text and relative-time strings ("just now", "2h ago") are part of
// the contract the frontend renders, so keep them verbatim when editing.
func (h *Handlers) Notifications(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	empID, _ := callerEmployeeID(r)
	ctx := r.Context()
	out := []dto.Notification{}

	switch caller.Role {
	case "admin":
		out = h.adminNotifications(ctx)
	case "manager":
		out = h.managerNotifications(ctx, empID)
	default:
		out = h.employeeNotifications(ctx, empID)
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// adminNotifications builds org-wide alerts: leave awaiting review, new hires
// still onboarding, flagged performance, and the monthly payroll reminder. Each
// data source is best-effort — on a query error we skip that alert rather than
// failing the whole endpoint.
func (h *Handlers) adminNotifications(ctx context.Context) []dto.Notification {
	out := []dto.Notification{}
	if pending, err := h.q.CountPendingLeave(ctx); err == nil && pending > 0 {
		out = append(out, dto.Notification{ID: "n-a1", Text: fmt.Sprintf("%d leave request(s) awaiting review", pending), When: "just now", Unread: true})
	}
	if rows, err := h.q.ListAllOnboardingTasks(ctx); err == nil {
		incomplete := map[string]bool{}
		for _, row := range rows {
			if !row.OnboardingTask.Done {
				incomplete[row.OnboardingTask.EmployeeID.String()] = true
			}
		}
		if len(incomplete) > 0 {
			out = append(out, dto.Notification{ID: "n-a2", Text: fmt.Sprintf("%d new hire(s) still onboarding", len(incomplete)), When: "1h ago", Unread: true})
		}
	}
	if perf, err := h.computePerformance(ctx); err == nil {
		for _, p := range perf {
			if p.Flagged && p.HasManagerReport {
				out = append(out, dto.Notification{ID: "n-perf-" + p.EmployeeID, Text: fmt.Sprintf("%s's performance needs attention (manager review)", p.Name), When: "today", Unread: true})
			}
		}
	}
	out = append(out, dto.Notification{ID: "n-a3", Text: "Payroll for 2026-07 is ready to run", When: "Today", Unread: false})
	return out
}

// managerNotifications builds alerts scoped to one manager: leave requests from
// their team, and direct reports who have never had a performance review.
func (h *Handlers) managerNotifications(ctx context.Context, empID uuid.UUID) []dto.Notification {
	out := []dto.Notification{}
	if reqs, err := h.q.ListLeaveRequestsByApprover(ctx, &empID); err == nil {
		myPending := 0
		for _, rq := range reqs {
			if rq.Status == "Pending" {
				myPending++
			}
		}
		if myPending > 0 {
			out = append(out, dto.Notification{ID: "n-m1", Text: fmt.Sprintf("%d leave request(s) from your team", myPending), When: "just now", Unread: true})
		}
	}
	if reports, err := h.q.ListEmployeesByManager(ctx, &empID); err == nil {
		noReview := 0
		for _, e := range reports {
			if _, err := h.q.LatestReviewForEmployee(ctx, e.ID); errors.Is(err, pgx.ErrNoRows) {
				noReview++
			}
		}
		if noReview > 0 {
			out = append(out, dto.Notification{ID: "n-m2", Text: fmt.Sprintf("Reviews due for %d direct report(s)", noReview), When: "2h ago", Unread: true})
		}
	}
	return out
}

// employeeNotifications builds personal alerts: recent decisions on the caller's
// own leave (capped at 3) and any performance review awaiting acknowledgement.
func (h *Handlers) employeeNotifications(ctx context.Context, empID uuid.UUID) []dto.Notification {
	out := []dto.Notification{}
	if reqs, err := h.q.MyLeaveRequests(ctx, empID); err == nil {
		count := 0
		for _, rq := range reqs {
			if rq.Status == "Pending" {
				continue
			}
			if count >= 3 {
				break
			}
			out = append(out, dto.Notification{
				ID: "n-e-" + rq.ID.String(), Text: fmt.Sprintf("Your %s leave was %s", rq.Type, strings.ToLower(rq.Status)),
				When: "recently", Unread: rq.Status == "Approved" || rq.Status == "Rejected",
			})
			count++
		}
	}
	if revs, err := h.q.ListReviewsByEmployee(ctx, empID); err == nil {
		for _, rv := range revs {
			if rv.Status == "Submitted" {
				out = append(out, dto.Notification{ID: "n-e-rev", Text: "You have a performance review to acknowledge", When: "1d ago", Unread: true})
				break
			}
		}
	}
	return out
}
