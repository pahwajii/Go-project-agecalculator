-- name: CreateUser :one
INSERT INTO users (name, dob)
VALUES ($1, $2)
RETURNING id, name, dob, created_at, updated_at;

-- name: GetUser :one
SELECT id, name, dob, created_at, updated_at
FROM users
WHERE id = $1;

-- name: GetAllUsers :many
SELECT id, name, dob, created_at, updated_at
FROM users
ORDER BY created_at DESC;

-- name: GetAllUsersPaginated :many
SELECT id, name, dob, created_at, updated_at
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateUser :one
UPDATE users
SET name = $1, dob = $2, updated_at = CURRENT_TIMESTAMP
WHERE id = $3
RETURNING id, name, dob, created_at, updated_at;

-- name: DeleteUser :execrows
DELETE FROM users
WHERE id = $1;

-- name: UserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE id = $1);
