-- name: MyLeaveRequests :many
SELECT * FROM leave_requests
WHERE employee_id = $1
ORDER BY applied_on DESC;

-- name: MyLeaveBalances :many
SELECT * FROM leave_balances
WHERE employee_id = $1
ORDER BY type;

-- name: ListAllLeaveRequests :many
SELECT sqlc.embed(lr), e.name AS employee_name, e.department AS employee_dept
FROM leave_requests lr
JOIN employees e ON e.id = lr.employee_id
ORDER BY lr.applied_on DESC;

-- name: ListLeaveRequestsByApprover :many
SELECT * FROM leave_requests
WHERE approver_id = $1
ORDER BY applied_on DESC;

-- name: GetLeaveRequest :one
SELECT * FROM leave_requests WHERE id = $1;

-- name: CreateLeaveRequest :one
INSERT INTO leave_requests (employee_id, type, start_date, end_date, days, reason, approver_id, applied_on)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: SetLeaveRequestStatus :one
UPDATE leave_requests SET status = $2, note = $3 WHERE id = $1 RETURNING *;

-- name: DeleteLeaveRequest :exec
DELETE FROM leave_requests WHERE id = $1;

-- name: GetLeaveBalance :one
SELECT * FROM leave_balances WHERE employee_id = $1 AND type = $2;

-- name: AddUsedLeaveDays :one
UPDATE leave_balances
SET used = LEAST(entitlement, used + sqlc.arg(days))
WHERE employee_id = sqlc.arg(employee_id) AND type = sqlc.arg(type)
RETURNING *;

-- name: SubUsedLeaveDays :exec
UPDATE leave_balances
SET used = GREATEST(0, used - sqlc.arg(days))
WHERE employee_id = sqlc.arg(employee_id) AND type = sqlc.arg(type);

-- name: ListLeavePolicies :many
SELECT * FROM leave_policies ORDER BY type;

-- name: UpsertLeaveBalance :exec
INSERT INTO leave_balances (employee_id, type, entitlement, used)
VALUES ($1, $2, $3, $4)
ON CONFLICT (employee_id, type) DO UPDATE
SET entitlement = EXCLUDED.entitlement, used = EXCLUDED.used;

-- name: UpsertLeavePolicy :one
INSERT INTO leave_policies (type, entitlement)
VALUES ($1, $2)
ON CONFLICT (type) DO UPDATE SET entitlement = EXCLUDED.entitlement
RETURNING *;
