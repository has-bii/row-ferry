-- name: ListUsers :many
SELECT * FROM users ORDER BY id;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = @id;
