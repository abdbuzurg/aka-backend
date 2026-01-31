-- name: CreateCarInventoryHistory :one
INSERT INTO car_inventory_histories(
  service_center_id,
  car_id,
  date,
  quantity,
  action
) VALUES (
  $1, $2, $3, $4, $5
) RETURNING *;

-- name: UpdateCarInventoryHistory :one
UPDATE car_inventory_histories
SET 
  service_center_id = COALESCE(sqlc.narg('service_center_id'), service_center_id),
  car_id = COALESCE(sqlc.narg('car_id'), car_id),
  date = COALESCE(sqlc.narg('date'), date),
  quantity = COALESCE(sqlc.narg('quantity'), quantity),
  action = COALESCE(sqlc.narg('action'), action)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteCarInventoryHistory :exec
DELETE FROM car_inventory_histories
WHERE id = $1;
