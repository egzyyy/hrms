-- name: ListHolidays :many
SELECT * FROM holidays ORDER BY date;

-- name: CreateHoliday :exec
INSERT INTO holidays (date, label, weekday) VALUES ($1, $2, $3)
ON CONFLICT (date) DO NOTHING;

-- name: ListActivity :many
SELECT * FROM activity ORDER BY sort_order;

-- name: CreateActivity :exec
INSERT INTO activity (text, when_label, sort_order) VALUES ($1, $2, $3);

-- name: CountPendingLeave :one
SELECT COUNT(*) FROM leave_requests WHERE status = 'Pending';

-- name: ListPendingLeaveWithEmployee :many
SELECT sqlc.embed(lr), e.name AS employee_name, e.department AS employee_dept
FROM leave_requests lr
JOIN employees e ON e.id = lr.employee_id
WHERE lr.status = 'Pending'
ORDER BY lr.applied_on DESC;
