-- name: ListPayrollRuns :many
SELECT * FROM payroll_runs ORDER BY period DESC;

-- name: GetPayrollRunByPeriod :one
SELECT * FROM payroll_runs WHERE period = $1;

-- name: LastPayrollRun :one
SELECT * FROM payroll_runs ORDER BY run_date DESC, period DESC LIMIT 1;

-- name: CreatePayrollRun :one
INSERT INTO payroll_runs (period, run_date, headcount, total_cost)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreatePayslip :exec
INSERT INTO payslips (run_id, employee_id, base_pay, allowances, deductions, net_pay)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: MyPayslips :many
SELECT sqlc.embed(p), r.period
FROM payslips p
JOIN payroll_runs r ON r.id = p.run_id
WHERE p.employee_id = $1
ORDER BY r.period DESC;
