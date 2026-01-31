-- name: CreateService :one
INSERT INTO services (
  brand_id,
  name
) VALUES (
  $1, $2
) RETURNING *;

-- name: UpdateService :one
UPDATE services
SET 
  brand_id = COALESCE(sqlc.narg('brand_id'), brand_id),
  name = COALESCE(sqlc.narg('name'), name)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteService :exec
DELETE FROM services
WHERE id = $1;