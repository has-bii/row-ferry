-- name: CreateUser :one
INSERT INTO users (email, display_name, password_hash, role, created_at, updated_at)
VALUES (@email, @display_name, @password_hash, @role, @now, @now)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower(@email);

-- name: CreateSession :exec
INSERT INTO sessions (id_hash, user_id, created_at, expires_at)
VALUES (@id_hash, @user_id, @created_at, @expires_at);

-- name: GetSessionUser :one
SELECT u.*
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.id_hash = @id_hash
  AND s.expires_at > @now
  AND u.disabled_at IS NULL;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id_hash = @id_hash;
