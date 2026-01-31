-- name: CreateServicePurchaseHistory :one
INSERT INTO service_purchase_histories(
  service_center_id,
  service_id,
  date,
  quantity,
  minutes_spent
) VALUES (
  $1, $2, $3, $4, $5
) RETURNING *;

-- name: UpdateServicePurchaseHistory :one
UPDATE service_purchase_histories
SET 
  service_center_id = COALESCE(sqlc.narg('service_center_id'), service_center_id),
  service_id = COALESCE(sqlc.narg('service_id'), service_id),
  date = COALESCE(sqlc.narg('date'), date),
  quantity = COALESCE(sqlc.narg('quantity'), quantity),
  minutes_spent = COALESCE(sqlc.narg('minutes_spent'), minutes_spent)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteServicePurchaseHistory :exec
DELETE FROM service_purchase_histories
WHERE id = $1;