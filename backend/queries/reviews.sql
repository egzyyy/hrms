-- name: ListReviewsByEmployee :many
SELECT * FROM reviews WHERE employee_id = $1 ORDER BY cycle DESC;

-- name: LatestReviewForEmployee :one
SELECT * FROM reviews WHERE employee_id = $1 ORDER BY cycle DESC LIMIT 1;

-- name: GetReview :one
SELECT * FROM reviews WHERE id = $1;

-- name: CreateReview :one
INSERT INTO reviews (employee_id, reviewer_id, cycle, ratings, strengths, improvements, comments)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: SetReviewStatus :one
UPDATE reviews SET status = $2 WHERE id = $1 RETURNING *;

-- name: ListReviewsForActiveEmployees :many
SELECT * FROM reviews
WHERE employee_id IN (SELECT id FROM employees WHERE status = 'Active');
