-- name: UpsertCarStock :one
INSERT INTO car_stocks(
  service_center_id,
  car_id,
  quantity
) VALUES (
  $1, $2, $3
)
ON CONFLICT (service_center_id, car_id)
DO UPDATE SET
  quantity = car_stocks.quantity + EXCLUDED.quantity
RETURNING *;
