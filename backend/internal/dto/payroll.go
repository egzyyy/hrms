package dto

import "hrms/backend/internal/db"

type PayrollRow struct {
	EmployeeID string `json:"employeeId"`
	Name       string `json:"name"`
	Base       int32  `json:"base"`
	Allowances int32  `json:"allowances"`
	Deductions int32  `json:"deductions"`
	Net        int32  `json:"net"`
}

type PayrollDraft struct {
	Period     string       `json:"period"`
	Rows       []PayrollRow `json:"rows"`
	TotalCost  int64        `json:"totalCost"`
	AlreadyRun bool         `json:"alreadyRun"`
}

type PayrollRun struct {
	ID        string `json:"id"`
	Period    string `json:"period"`
	RunDate   string `json:"runDate"`
	Headcount int32  `json:"headcount"`
	TotalCost int64  `json:"totalCost"`
	Status    string `json:"status"`
}

func FromPayrollRun(r db.PayrollRun) PayrollRun {
	return PayrollRun{
		ID: r.ID.String(), Period: r.Period, RunDate: r.RunDate.Format(DateFmt),
		Headcount: r.Headcount, TotalCost: r.TotalCost, Status: r.Status,
	}
}

type MyPayslip struct {
	ID         string `json:"id"`
	Period     string `json:"period"`
	BasePay    int32  `json:"basePay"`
	Allowances int32  `json:"allowances"`
	Deductions int32  `json:"deductions"`
	NetPay     int32  `json:"netPay"`
	Gross      int32  `json:"gross"`
}
