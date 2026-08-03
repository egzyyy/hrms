package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
	"hrms/backend/internal/service"
)

// This file handles the leave module. Endpoints fall into three groups by who
// may call them: "self" (any employee, acting on their own leave), "approver"
// (managers/admins acting on requests assigned to them), and "admin" (org-wide).
// The employee's own id always comes from their token, never the URL, so one
// user can't act as another.

// --- self endpoints (employee id from JWT) ---

// MyLeaveRequests handles GET /me/leave: the caller's own leave requests.
func (h *Handlers) MyLeaveRequests(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	rows, err := h.q.MyLeaveRequests(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load requests")
		return
	}
	out := make([]dto.LeaveRequest, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.FromLeaveRequest(r))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// MyLeaveBalances handles GET /me/leave/balances: how many days of each leave
// type the caller has left (entitlement minus used).
func (h *Handlers) MyLeaveBalances(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	rows, err := h.q.MyLeaveBalances(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load balances")
		return
	}
	httpapi.JSON(w, http.StatusOK, toSelfBalances(rows))
}

// RequestLeave handles POST /leave: an employee applies for leave. Besides the
// usual decode/validate, it works out WHO must approve the request (the
// employee's manager, or the first admin as a fallback) and computes the number
// of leave days, then stores it as a Pending request.
func (h *Handlers) RequestLeave(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var in dto.LeaveRequestInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !validLeaveType(in.Type) {
		httpapi.Error(w, http.StatusBadRequest, "invalid leave type")
		return
	}
	start, err := time.Parse(dto.DateFmt, in.StartDate)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid startDate")
		return
	}
	end, err := time.Parse(dto.DateFmt, in.EndDate)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid endDate")
		return
	}
	if end.Before(start) {
		httpapi.Error(w, http.StatusBadRequest, "endDate must be on or after startDate")
		return
	}

	emp, err := h.q.GetEmployee(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load employee")
		return
	}
	// Approver: the employee's manager, or the admin as fallback.
	approver := emp.ManagerID
	if approver == nil {
		admin, err := h.q.GetFirstAdmin(r.Context())
		if err != nil {
			httpapi.Error(w, http.StatusInternalServerError, "no approver available")
			return
		}
		approver = &admin.ID
	}

	now := time.Now().In(h.tz)
	appliedOn := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	req, err := h.q.CreateLeaveRequest(r.Context(), db.CreateLeaveRequestParams{
		EmployeeID: empID, Type: in.Type, StartDate: start, EndDate: end,
		Days: service.LeaveDays(start, end), Reason: in.Reason,
		ApproverID: approver, AppliedOn: appliedOn,
	})
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "could not create request")
		return
	}
	httpapi.JSON(w, http.StatusCreated, dto.FromLeaveRequest(req))
}

// CancelLeave handles DELETE /leave/{id}: an employee cancels their own request.
// If the request was already approved, its days were deducted from the balance,
// so cancelling must give them back. Restoring the balance AND deleting the
// request must both happen or neither — otherwise a crash in between could leave
// the balance wrong. That "all-or-nothing" guarantee is what a transaction gives.
func (h *Handlers) CancelLeave(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	req, err := h.q.GetLeaveRequest(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	// Ownership check: you can only cancel your OWN request.
	if req.EmployeeID != empID {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	// Begin a transaction. Everything done via qtx below is provisional until
	// Commit; if we return early, the deferred Rollback undoes it all.
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	// Rollback is safe to call even after a successful Commit (it becomes a
	// no-op), so deferring it guarantees cleanup on every error path.
	defer tx.Rollback(r.Context())
	qtx := h.q.WithTx(tx) // same queries, but run inside this transaction
	if req.Status == "Approved" {
		// Give the previously-deducted days back to the balance.
		if err := qtx.SubUsedLeaveDays(r.Context(), db.SubUsedLeaveDaysParams{EmployeeID: req.EmployeeID, Type: req.Type, Days: req.Days}); err != nil {
			httpapi.Error(w, http.StatusInternalServerError, "could not restore balance")
			return
		}
	}
	if err := qtx.DeleteLeaveRequest(r.Context(), id); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not cancel")
		return
	}
	// Commit makes both changes permanent together.
	if err := tx.Commit(r.Context()); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not commit")
		return
	}
	// 204 No Content: success, and there's no body to return.
	w.WriteHeader(http.StatusNoContent)
}

// validLeaveType guards against arbitrary leave types; only these three are real.
func validLeaveType(t string) bool {
	return t == "Annual" || t == "Sick" || t == "Unpaid"
}

// --- approver endpoints (approver id from JWT) ---

// ListForApprover handles GET /leave/approver: requests assigned to the caller
// to approve or reject.
func (h *Handlers) ListForApprover(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	rows, err := h.q.ListLeaveRequestsByApprover(r.Context(), &empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load requests")
		return
	}
	out := make([]dto.LeaveRequest, 0, len(rows))
	for _, r := range rows {
		out = append(out, dto.FromLeaveRequest(r))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// TeamRequests handles GET /leave/team: a richer view for approvers that adds,
// per request, the employee's name/department, their remaining balance, and how
// many other team requests overlap the same dates (ConflictCount) — so a manager
// can see coverage gaps before approving.
func (h *Handlers) TeamRequests(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	rows, err := h.q.ListLeaveRequestsByApprover(r.Context(), &empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load requests")
		return
	}
	// Build the list of date windows once so ConflictCount can compare each
	// request against all the others.
	windows := make([]service.LeaveWindow, len(rows))
	for i, rq := range rows {
		windows[i] = service.LeaveWindow{ID: rq.ID, EmployeeID: rq.EmployeeID, Status: rq.Status, Start: rq.StartDate, End: rq.EndDate}
	}
	out := make([]dto.TeamLeaveItem, 0, len(rows))
	for i, rq := range rows {
		emp, _ := h.q.GetEmployee(r.Context(), rq.EmployeeID)
		var remaining, entitlement int32
		if bal, err := h.q.GetLeaveBalance(r.Context(), db.GetLeaveBalanceParams{EmployeeID: rq.EmployeeID, Type: rq.Type}); err == nil {
			entitlement = bal.Entitlement
			remaining = bal.Entitlement - bal.Used
		}
		out = append(out, dto.TeamLeaveItem{
			Request: dto.FromLeaveRequest(rq), EmployeeName: emp.Name, EmployeeDept: emp.Department,
			Remaining: remaining, Entitlement: entitlement,
			ConflictCount: service.ConflictCount(windows[i], windows),
		})
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// ApproveLeave handles POST /leave/{id}/approve. Approving does two things that
// must stay in sync: mark the request Approved AND deduct the days from the
// employee's balance. Like CancelLeave, both run in one transaction so a failure
// can never approve the leave without also charging the balance (or vice versa).
func (h *Handlers) ApproveLeave(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	req, err := h.q.GetLeaveRequest(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	// Only the assigned approver (or an admin) may act on this request.
	if !canActOnRequest(caller, req) {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	// Approve and deduct balance atomically (see CancelLeave for the pattern).
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback(r.Context())
	qtx := h.q.WithTx(tx)
	updated, err := qtx.SetLeaveRequestStatus(r.Context(), db.SetLeaveRequestStatusParams{ID: id, Status: "Approved", Note: req.Note})
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not approve")
		return
	}
	if _, err := qtx.AddUsedLeaveDays(r.Context(), db.AddUsedLeaveDaysParams{EmployeeID: req.EmployeeID, Type: req.Type, Days: req.Days}); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not update balance")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not commit")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromLeaveRequest(updated))
}

// RejectLeave handles POST /leave/{id}/reject. Rejecting only changes the status
// (no balance was deducted for a Pending request), so no transaction is needed.
// An optional note explains the decision.
func (h *Handlers) RejectLeave(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	req, err := h.q.GetLeaveRequest(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	if !canActOnRequest(caller, req) {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	var body struct {
		Note *string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	updated, err := h.q.SetLeaveRequestStatus(r.Context(), db.SetLeaveRequestStatusParams{ID: id, Status: "Rejected", Note: body.Note})
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not reject")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromLeaveRequest(updated))
}

// --- admin endpoints ---

// ListAllLeave handles GET /leave: every leave request org-wide, each joined
// with its employee's name and department. Admin-only.
func (h *Handlers) ListAllLeave(w http.ResponseWriter, r *http.Request) {
	rows, err := h.q.ListAllLeaveRequests(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load requests")
		return
	}
	out := make([]dto.LeaveWithEmployee, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.LeaveWithEmployee{
			Request: dto.FromLeaveRequest(row.LeaveRequest), EmployeeName: row.EmployeeName, EmployeeDept: row.EmployeeDept,
		})
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// --- policies ---

// ListPolicies handles GET /policies: the leave entitlement (days per year) for
// each leave type. Readable by any logged-in user.
func (h *Handlers) ListPolicies(w http.ResponseWriter, r *http.Request) {
	rows, err := h.q.ListLeavePolicies(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load policies")
		return
	}
	out := make([]dto.LeavePolicy, 0, len(rows))
	for _, p := range rows {
		out = append(out, dto.LeavePolicy{Type: p.Type, Entitlement: p.Entitlement})
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// UpdatePolicy handles PATCH /policies/{type}: set the entitlement for one leave
// type. "Upsert" means insert-or-update — it creates the policy row if missing,
// otherwise updates it. Admin-only.
func (h *Handlers) UpdatePolicy(w http.ResponseWriter, r *http.Request) {
	typ := chi.URLParam(r, "type")
	var body struct {
		Entitlement int32 `json:"entitlement"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	p, err := h.q.UpsertLeavePolicy(r.Context(), db.UpsertLeavePolicyParams{Type: typ, Entitlement: body.Entitlement})
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "could not update policy")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.LeavePolicy{Type: p.Type, Entitlement: p.Entitlement})
}

// --- team ---

// TeamMembers handles GET /team: the direct reports of the calling manager
// (found by matching their id against each employee's manager_id).
func (h *Handlers) TeamMembers(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	rows, err := h.q.ListEmployeesByManager(r.Context(), &empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load team")
		return
	}
	out := make([]dto.Employee, 0, len(rows))
	for _, e := range rows {
		out = append(out, dto.FromEmployee(e))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// --- helpers ---

// toSelfBalances maps DB balance rows to the DTO the frontend expects, computing
// Remaining = Entitlement - Used so the client doesn't have to.
func toSelfBalances(rows []db.LeaveBalance) []dto.SelfLeaveBalance {
	out := make([]dto.SelfLeaveBalance, 0, len(rows))
	for _, b := range rows {
		out = append(out, dto.SelfLeaveBalance{Type: b.Type, Entitlement: b.Entitlement, Used: b.Used, Remaining: b.Entitlement - b.Used})
	}
	return out
}

// canActOnRequest reports whether the caller may approve/reject req: admins can
// act on anything, everyone else only on requests where they are the assigned
// approver. This is the row-level check the approve/reject routes rely on.
func canActOnRequest(c httpapi.Caller, req db.LeaveRequest) bool {
	if c.Role == "admin" {
		return true
	}
	return req.ApproverID != nil && req.ApproverID.String() == c.EmployeeID
}
