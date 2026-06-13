-- name: CreateUser :exec
INSERT INTO users (id, email, password, created_at)
VALUES ($1, $2, $3, $4);

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1 LIMIT 1;
