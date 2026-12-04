-- name: CreateSession :one
INSERT INTO sessions (id, "userId", "expiresAt")
VALUES ($1, $2, now() + interval '24 hours')
RETURNING *;

-- name: GetActiveSession :one
SELECT s."userId", u.role
FROM sessions s
JOIN users u ON u.id = s."userId"
WHERE s.id = $1 AND s."expiresAt" > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = $1;

-- name: DeleteExpiredSessionsByUser :exec
DELETE FROM sessions WHERE "userId" = $1 AND "expiresAt" <= now();
