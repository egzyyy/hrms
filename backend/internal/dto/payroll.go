package dto

import "hrms/backend/internal/db"

// PayrollRow is one employee's computed pay for a period: Net = Base +
// Allowances - Deductions.
type PayrollRow struct {
	EmployeeID string `json:"employeeId"`
	Name       string `json:"name"`
	Base       int32  `json:"base"`
	Allowances int32  `json:"allowances"`
	Deductions int32  `json:"deductions"`
	Net        int32  `json:"net"`
}

// PayrollDraft is the preview returned before payroll is committed. AlreadyRun
// tells the UI whether this period was already processed.
type PayrollDraft struct {
	Period     string       `json:"period"`
	Rows       []PayrollRow `json:"rows"`
	TotalCost  int64        `json:"totalCost"`
	AlreadyRun bool         `json:"alreadyRun"`
}

// PayrollRun is a committed payroll run (the summary record, not the payslips).
type PayrollRun struct {
	ID        string `json:"id"`
	Period    string `json:"period"`
	RunDate   string `json:"runDate"`
	Headcount int32  `json:"headcount"`
	TotalCost int64  `json:"totalCost"`
	Status    string `json:"status"`
}

// FromPayrollRun converts a DB payroll_run row into its API DTO.
func FromPayrollRun(r db.PayrollRun) PayrollRun {
	return PayrollRun{
		ID: r.ID.String(), Period: r.Period, RunDate: r.RunDate.Format(DateFmt),
		Headcount: r.Headcount, TotalCost: r.TotalCost, Status: r.Status,
	}
}

// MyPayslip is a single payslip as shown to the employee it belongs to, with
// Gross (base + allowances) pre-computed.
type MyPayslip struct {
	ID         string `json:"id"`
	Period     string `json:"period"`
	BasePay    int32  `json:"basePay"`
	Allowances int32  `json:"allowances"`
	Deductions int32  `json:"deductions"`
	NetPay     int32  `json:"netPay"`
	Gross      int32  `json:"gross"`
}
