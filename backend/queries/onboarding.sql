-- name: ListOnboardingTasksByEmployee :many
SELECT * FROM onboarding_tasks WHERE employee_id = $1 ORDER BY id;

-- name: ListAllOnboardingTasks :many
SELECT sqlc.embed(t), e.name AS employee_name, e.title AS employee_title
FROM onboarding_tasks t
JOIN employees e ON e.id = t.employee_id;

-- name: GetOnboardingTask :one
SELECT * FROM onboarding_tasks WHERE id = $1;

-- name: ToggleOnboardingTask :one
UPDATE onboarding_tasks SET done = NOT done WHERE id = $1 RETURNING *;

-- name: CreateOnboardingTask :exec
INSERT INTO onboarding_tasks (employee_id, task_name, description, due_date, done)
VALUES ($1, $2, $3, $4, $5);
