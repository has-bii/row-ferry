-- name: UpdateUserDisplayName :one
UPDATE users SET display_name = @display_name, updated_at = @now
WHERE id = @id
RETURNING *;

-- name: GetUserPasswordHash :one
SELECT password_hash FROM users WHERE id = @id;

-- name: UpdateUserPasswordHash :exec
UPDATE users SET password_hash = @password_hash, updated_at = @now
WHERE id = @id;

-- name: DeleteOtherSessions :exec
DELETE FROM sessions WHERE user_id = @user_id AND id_hash <> @keep_id_hash;
