-- name: LockActiveAdminIDs :many
SELECT id FROM users
WHERE role = 'admin' AND disabled_at IS NULL
ORDER BY id
FOR UPDATE;

-- name: GetUserByIDForUpdate :one
SELECT * FROM users WHERE id = @id FOR UPDATE;

-- name: UpdateUserProfile :one
UPDATE users SET email = @email, display_name = @display_name, role = @role, updated_at = @now
WHERE id = @id
RETURNING *;

-- name: SetUserDisabledAt :one
UPDATE users SET disabled_at = sqlc.narg(disabled_at), updated_at = @now
WHERE id = @id
RETURNING *;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = @user_id;
