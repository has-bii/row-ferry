-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(sqlc.arg(email));

-- name: ListUsers :many
SELECT * FROM users ORDER BY "createdAt", id;

-- name: CreateUser :one
INSERT INTO users (email, name, role, "passwordHash")
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateUserByID :one
UPDATE users SET
    email = COALESCE(sqlc.narg('email'), email),
    name = COALESCE(sqlc.narg('name'), name),
    role = COALESCE(sqlc.narg('role'), role),
    "passwordHash" = COALESCE(sqlc.narg('password_hash'), "passwordHash")
WHERE id = $1
RETURNING *;

-- name: DeleteUserByID :execrows
DELETE FROM users WHERE id = $1;

-- name: LockAdmins :many
SELECT id FROM users WHERE role = 'admin' ORDER BY id FOR UPDATE;

-- name: DeleteSessionsByUser :exec
DELETE FROM sessions WHERE "userId" = $1;
