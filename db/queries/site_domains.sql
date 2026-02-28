-- name: GetSiteDomain :one
SELECT * FROM site_domains
WHERE id = ? LIMIT 1;

-- name: GetSiteDomainByDomain :one
SELECT * FROM site_domains
WHERE domain = ? LIMIT 1;

-- name: ListSiteDomainsBySite :many
SELECT * FROM site_domains
WHERE site_id = ?
ORDER BY is_primary DESC;

-- name: CreateSiteDomain :one
INSERT INTO site_domains (
  id, site_id, domain, is_primary
) VALUES (
  ?, ?, ?, ?
)
RETURNING *;

-- name: SetPrimaryDomain :exec
UPDATE site_domains
SET is_primary = (id = ?)
WHERE site_id = ?;

-- name: DeleteSiteDomain :exec
DELETE FROM site_domains
WHERE id = ?;

-- name: DeleteSiteDomainsBySite :exec
DELETE FROM site_domains
WHERE site_id = ?;
