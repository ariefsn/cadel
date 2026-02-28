-- name: GetSiteSSL :one
SELECT * FROM site_ssl
WHERE site_id = ? LIMIT 1;

-- name: CreateSiteSSL :one
INSERT INTO site_ssl (
  site_id, provider, custom_cert_path, custom_key_path, email
) VALUES (
  ?, ?, ?, ?, ?
)
RETURNING *;

-- name: UpdateSiteSSL :exec
UPDATE site_ssl
SET provider = ?,
    custom_cert_path = ?,
    custom_key_path = ?,
    email = ?
WHERE site_id = ?;

-- name: DeleteSiteSSL :exec
DELETE FROM site_ssl
WHERE site_id = ?;
