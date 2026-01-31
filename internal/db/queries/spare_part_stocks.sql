-- name: UpsertSparePartStock :one
INSERT INTO spare_part_stocks(
  service_center_id,
  spare_part_id,
  quantity
) VALUES (
  $1, $2, $3
)
ON CONFLICT (service_center_id, spare_part_id)
DO UPDATE SET
  quantity = spare_part_stocks.quantity + EXCLUDED.quantity
RETURNING *;
