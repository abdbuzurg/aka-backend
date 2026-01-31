-- name: CreateServiceCenter :one
INSERT INTO service_centers(
  brand_id,
  name,
  address,
  phone_number
) VALUES (
  $1, $2, $3, $4
) RETURNING *;

-- name: UpdateServiceCenter :one
UPDATE service_centers
SET
  brand_id = COALESCE(sqlc.narg('brand_id'), brand_id),
  name = COALESCE(sqlc.narg('name'), name),
  address = COALESCE(sqlc.narg('address'), address),
  phone_number = COALESCE(sqlc.narg('phone_number'), phone_number)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteServiceCenter :exec
DELETE FROM service_centers
WHERE id = $1;