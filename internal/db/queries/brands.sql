-- name: CreateBrand :one
INSERT INTO brands(
  name
) VALUES (
  $1
) RETURNING *;

-- name: UpdateBrand :one
UPDATE brands 
SET
  name = COALESCE(sqlc.narg('name'), name)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteBrand :exec
DELETE FROM brands
WHERE id = $1;

-- name: GetBrandByID :one
SELECT *
FROM brands
WHERE id = $1;

-- name: ListBrands :many
SELECT *
FROM brands;