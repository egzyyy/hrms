-- name: GetAttendance :one
SELECT * FROM attendance WHERE employee_id = $1 AND date = $2;

-- name: ListAttendanceByDate :many
SELECT * FROM attendance WHERE date = $1;

-- name: CheckIn :one
INSERT INTO attendance (employee_id, date, check_in)
VALUES ($1, $2, sqlc.arg(check_in))
ON CONFLICT (employee_id, date)
DO UPDATE SET check_in = COALESCE(attendance.check_in, EXCLUDED.check_in)
RETURNING *;

-- name: CheckOut :one
INSERT INTO attendance (employee_id, date, check_out)
VALUES ($1, $2, sqlc.arg(check_out))
ON CONFLICT (employee_id, date)
DO UPDATE SET check_out = COALESCE(attendance.check_out, EXCLUDED.check_out)
RETURNING *;

-- name: SeedAttendance :exec
INSERT INTO attendance (employee_id, date, check_in, check_out)
VALUES ($1, $2, sqlc.arg(check_in), sqlc.arg(check_out))
ON CONFLICT (employee_id, date) DO NOTHING;

-- name: ListApprovedLeaveForEmployee :many
SELECT * FROM leave_requests WHERE employee_id = $1 AND status = 'Approved';
