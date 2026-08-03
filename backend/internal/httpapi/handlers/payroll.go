package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
	"hrms/backend/internal/service"
)

// PayrollDraft handles GET /payroll/draft?period=YYYY-MM: a PREVIEW of what
// payroll would be for the given period. It computes each active employee's pay
// (base + allowance - deductions) and the total, WITHOUT saving anything. The
// AlreadyRun flag tells the UI whether a real run already exists for the period
// so it can disable the "Run" button. Admin-only.
func (h *Handlers) PayrollDraft(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period") // read ?period= from the query string
	active, err := h.q.ListActiveEmployees(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	rows := make([]dto.PayrollRow, 0, len(active))
	var totalCost int64
	for _, e := range active {
		ded := service.PayrollDeductions(e.BaseSalary)
		rows = append(rows, dto.PayrollRow{
			EmployeeID: e.ID.String(), Name: e.Name, Base: e.BaseSalary,
			Allowances: service.Allowance, Deductions: ded,
			Net: e.BaseSalary + service.Allowance - ded,
		})
		totalCost += int64(e.BaseSalary) + service.Allowance
	}
	// A nil error means a run for this period was found -> already run.
	_, err = h.q.GetPayrollRunByPeriod(r.Context(), period)
	alreadyRun := err == nil
	httpapi.JSON(w, http.StatusOK, dto.PayrollDraft{Period: period, Rows: rows, TotalCost: totalCost, AlreadyRun: alreadyRun})
}

// PayrollHistory handles GET /payroll: the list of past payroll runs. Admin-only.
func (h *Handlers) PayrollHistory(w http.ResponseWriter, r *http.Request) {
	runs, err := h.q.ListPayrollRuns(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load payroll runs")
		return
	}
	out := make([]dto.PayrollRun, 0, len(runs))
	for _, run := range runs {
		out = append(out, dto.FromPayrollRun(run))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// RunPayroll handles POST /payroll/run: actually executes payroll for a period.
// It creates one payroll_run row plus a payslip for every active employee, all
// inside a single transaction — so a failure partway through can't leave a run
// with only half its payslips. Running the same period twice is blocked.
// Admin-only.
func (h *Handlers) RunPayroll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Period string `json:"period"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Period == "" {
		httpapi.Error(w, http.StatusBadRequest, "period is required")
		return
	}
	// Duplicate-run guard: refuse if this period already has a run. Here a nil
	// error means "found" (so it's a duplicate); ErrNoRows means "not found"
	// (good, proceed); anything else is a real DB failure.
	if _, err := h.q.GetPayrollRunByPeriod(r.Context(), body.Period); err == nil {
		httpapi.Error(w, http.StatusBadRequest, "Payroll already run for this period")
		return
	} else if !errors.Is(err, pgx.ErrNoRows) {
		httpapi.Error(w, http.StatusInternalServerError, "could not check payroll")
		return
	}

	active, err := h.q.ListActiveEmployees(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	var totalCost int64
	for _, e := range active {
		totalCost += int64(e.BaseSalary) + service.Allowance
	}

	// One transaction wraps the run + all payslips (see the atomicity note in
	// leave.go's CancelLeave for how Begin/Rollback/Commit fit together).
	tx, err := h.pool.Begin(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not start transaction")
		return
	}
	defer tx.Rollback(r.Context())
	qtx := h.q.WithTx(tx)

	run, err := qtx.CreatePayrollRun(r.Context(), db.CreatePayrollRunParams{
		Period: body.Period, RunDate: h.today(), Headcount: int32(len(active)), TotalCost: totalCost,
	})
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not create run")
		return
	}
	// One payslip per active employee, all attached to this run.
	for _, e := range active {
		ded := service.PayrollDeductions(e.BaseSalary)
		if err := qtx.CreatePayslip(r.Context(), db.CreatePayslipParams{
			RunID: run.ID, EmployeeID: e.ID, BasePay: e.BaseSalary, Allowances: service.Allowance,
			Deductions: ded, NetPay: e.BaseSalary + service.Allowance - ded,
		}); err != nil {
			httpapi.Error(w, http.StatusInternalServerError, "could not create payslip")
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not commit")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromPayrollRun(run))
}

// MyPayslips handles GET /me/payslips: the caller's own payslips across all
// periods, with gross (base + allowances) computed for display.
func (h *Handlers) MyPayslips(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	rows, err := h.q.MyPayslips(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load payslips")
		return
	}
	out := make([]dto.MyPayslip, 0, len(rows))
	for _, row := range rows {
		p := row.Payslip
		out = append(out, dto.MyPayslip{
			ID: p.ID.String(), Period: row.Period, BasePay: p.BasePay, Allowances: p.Allowances,
			Deductions: p.Deductions, NetPay: p.NetPay, Gross: p.BasePay + p.Allowances,
		})
	}
	httpapi.JSON(w, http.StatusOK, out)
}
