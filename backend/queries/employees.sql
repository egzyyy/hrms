-- name: ListEmployees :many
SELECT * FROM employees ORDER BY name;

-- name: ListActiveEmployees :many
SELECT * FROM employees WHERE status = 'Active' ORDER BY name;

-- name: GetEmployee :one
SELECT * FROM employees WHERE id = $1;

-- name: CreateEmployee :one
INSERT INTO employees (name, email, phone, department, title, manager_id, start_date, base_salary, role, attendance_rate)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateEmployee :one
UPDATE employees
SET name = $2, email = $3, phone = $4, department = $5, title = $6,
    manager_id = $7, start_date = $8, base_salary = $9, role = $10, status = $11
WHERE id = $1
RETURNING *;

-- name: DeactivateEmployee :one
UPDATE employees SET status = 'Inactive' WHERE id = $1 RETURNING *;

-- name: ListEmployeesByManager :many
SELECT * FROM employees WHERE manager_id = $1 ORDER BY name;

-- name: GetFirstAdmin :one
SELECT * FROM employees WHERE role = 'admin' ORDER BY start_date, id LIMIT 1;
