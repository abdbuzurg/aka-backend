-- name: CreateServiceBindingToServiceCenter :one
INSERT INTO service_center_services(
  service_center_id,
  service_id,
  brand_id
) VALUES (
  $1, $2, $3
) RETURNING *;

-- name: DeleteServiceBindingToServiceCenter :exec
DELETE FROM service_center_services
WHERE id = $1;
