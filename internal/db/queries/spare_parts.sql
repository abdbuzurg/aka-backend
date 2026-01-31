-- name: CreateSparePart :one
INSERT INTO spare_parts(
  brand_id,
  name
) VALUES (
  $1, $2
) RETURNING *;

-- name: UpdateSparePart :one
UPDATE spare_parts
SET 
  brand_id = COALESCE(sqlc.narg('brand_id'), brand_id),
  name = COALESCE(sqlc.narg('name'), name)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteSparePart :exec
DELETE FROM spare_parts
WHERE id = $1;