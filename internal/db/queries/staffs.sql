-- name: CreateStaff :one
INSERT INTO staffs(
  service_center_id,
  name,
  position,
  hire_date,
  fire_date
) VALUES (
  $1, $2, $3, $4, $5
) RETURNING *;

-- name: UpdateStaff :one
UPDATE staffs
SET 
  service_center_id  = COALESCE(sqlc.narg('service_center_id'), service_center_id),
  name = COALESCE(sqlc.narg('name'), name),
  position = COALESCE(sqlc.narg('position'), position),
  hire_date = COALESCE(sqlc.narg('hire_date'), hire_date),
  fire_date = COALESCE(sqlc.narg('fire_date'), fire_date)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteStaff :exec
DELETE FROM staffs
WHERE id = $1;
