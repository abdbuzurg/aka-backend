-- name: CreateSparePartInventoryHistory :one
INSERT INTO spare_part_inventory_histories(
  service_center_id,
  spare_part_id,
  date,
  quantity,
  action
) VALUES (
  $1, $2, $3, $4, $5
) RETURNING *;

-- name: UpdateSparePartInventoryHistory :one
UPDATE spare_part_inventory_histories
SET 
  service_center_id = COALESCE(sqlc.narg('service_center_id'), service_center_id),
  spare_part_id = COALESCE(sqlc.narg('spare_part_id'), spare_part_id),
  date = COALESCE(sqlc.narg('date'), date),
  quantity = COALESCE(sqlc.narg('quantity'), quantity),
  action = COALESCE(sqlc.narg('action'), action)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteSparePartInventoryHistory :exec
DELETE FROM spare_part_inventory_histories
WHERE id = $1;
