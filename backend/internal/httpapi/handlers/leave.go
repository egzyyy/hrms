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

// --- self endpoints (employee id from JWT) ---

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
	if req.EmployeeID != empID {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	// Cancelling an already-approved request returns the deducted days to the
	// balance; do the restore and delete atomically.
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback(r.Context())
	qtx := h.q.WithTx(tx)
	if req.Status == "Approved" {
		if err := qtx.SubUsedLeaveDays(r.Context(), db.SubUsedLeaveDaysParams{EmployeeID: req.EmployeeID, Type: req.Type, Days: req.Days}); err != nil {
			httpapi.Error(w, http.StatusInternalServerError, "could not restore balance")
			return
		}
	}
	if err := qtx.DeleteLeaveRequest(r.Context(), id); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not cancel")
		return
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not commit")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validLeaveType(t string) bool {
	return t == "Annual" || t == "Sick" || t == "Unpaid"
}

// --- approver endpoints (approver id from JWT) ---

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
	if !canActOnRequest(caller, req) {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	// Approve and deduct balance atomically.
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

func toSelfBalances(rows []db.LeaveBalance) []dto.SelfLeaveBalance {
	out := make([]dto.SelfLeaveBalance, 0, len(rows))
	for _, b := range rows {
		out = append(out, dto.SelfLeaveBalance{Type: b.Type, Entitlement: b.Entitlement, Used: b.Used, Remaining: b.Entitlement - b.Used})
	}
	return out
}

func canActOnRequest(c httpapi.Caller, req db.LeaveRequest) bool {
	if c.Role == "admin" {
		return true
	}
	return req.ApproverID != nil && req.ApproverID.String() == c.EmployeeID
}
