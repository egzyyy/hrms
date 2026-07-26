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

func (h *Handlers) PayrollDraft(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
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
	_, err = h.q.GetPayrollRunByPeriod(r.Context(), period)
	alreadyRun := err == nil
	httpapi.JSON(w, http.StatusOK, dto.PayrollDraft{Period: period, Rows: rows, TotalCost: totalCost, AlreadyRun: alreadyRun})
}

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

func (h *Handlers) RunPayroll(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Period string `json:"period"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Period == "" {
		httpapi.Error(w, http.StatusBadRequest, "period is required")
		return
	}
	// Duplicate-run guard.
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
