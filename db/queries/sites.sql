-- name: GetSite :one
SELECT * FROM sites
WHERE id = ? LIMIT 1;

-- name: ListSites :many
SELECT * FROM sites
ORDER BY created_at DESC;

-- name: CreateSite :one
INSERT INTO sites (
  id, type, upstream, static_path, enabled
) VALUES (
  ?, ?, ?, ?, ?
)
RETURNING *;

-- name: UpdateSite :exec
UPDATE sites
SET type = ?,
    upstream = ?,
    static_path = ?,
    enabled = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteSite :exec
DELETE FROM sites
WHERE id = ?;
