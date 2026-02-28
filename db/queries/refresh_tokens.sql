-- name: GetRefreshToken :one
SELECT * FROM refresh_tokens
WHERE id = ? LIMIT 1;

-- name: GetRefreshTokenByHash :one
SELECT * FROM refresh_tokens
WHERE token_hash = ? LIMIT 1;

-- name: ListRefreshTokensByUser :many
SELECT * FROM refresh_tokens
WHERE user_id = ?
ORDER BY created_at DESC;

-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
  id, user_id, token_hash, expires_at
) VALUES (
  ?, ?, ?, ?
)
RETURNING *;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteRefreshToken :exec
DELETE FROM refresh_tokens
WHERE id = ?;

-- name: DeleteExpiredRefreshTokens :exec
DELETE FROM refresh_tokens
WHERE expires_at < CURRENT_TIMESTAMP;
