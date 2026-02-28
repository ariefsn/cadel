-- name: GetResetToken :one
SELECT * FROM reset_tokens
WHERE id = ? LIMIT 1;

-- name: GetResetTokenByHash :one
SELECT * FROM reset_tokens
WHERE token_hash = ? LIMIT 1;

-- name: CreateResetToken :one
INSERT INTO reset_tokens (
  id, user_id, token_hash, expires_at
) VALUES (
  ?, ?, ?, ?
)
RETURNING *;

-- name: MarkResetTokenUsed :exec
UPDATE reset_tokens
SET used_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteResetToken :exec
DELETE FROM reset_tokens
WHERE id = ?;

-- name: DeleteExpiredResetTokens :exec
DELETE FROM reset_tokens
WHERE expires_at < CURRENT_TIMESTAMP;
