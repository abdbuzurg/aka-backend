-- name: CreateCar :one
INSERT INTO cars(
  brand_id,
  name,
  model,
  transmission_type,
  configuration,
  drive_type
) VALUES (
  $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: UpdateCar :one
UPDATE cars
SET 
  brand_id = COALESCE(sqlc.narg('brand_id'), brand_id),
  name = COALESCE(sqlc.narg('name'), name),
  transmission_type = COALESCE(sqlc.narg('transmission_type'), transmission_type),
  configuration = COALESCE(sqlc.narg('configuration'), configuration),
  drive_type = COALESCE(sqlc.narg('drive_type'), drive_type)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteCarByID :exec
DELETE FROM cars
WHERE id = $1;

-- name: ListCars :many
SELECT *
FROM cars;

-- name: ListCarsByBrandID :many
SELECT *
FROM cars
WHERE brand_id = $1;

-- name: GetCarByID :one
SELECT *
FROM cars
WHERE id = $1;