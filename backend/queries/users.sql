-- name: GetAuthByEmail :one
SELECT u.id, u.email, u.password_hash, u.role, u.employee_id, e.name AS employee_name
FROM users u
JOIN employees e ON e.id = u.employee_id
WHERE u.email = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash, role, employee_id)
VALUES ($1, $2, $3, $4)
RETURNING *;
