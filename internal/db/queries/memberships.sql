-- name: CreateMembership :one
INSERT INTO memberships (
  user_id, 
  scope, 
  scope_id, 
  role
) VALUES (
  $1, $2, $3, $4
) RETURNING *;

-- name: UpdateMemebership :one
UPDATE memberships
SET
  user_id = COALESCE(sqlc.narg('user_id'), user_id),
  scope = COALESCE(sqlc.narg('scope'), scope),
  scope_id = sqlc.narg('scope_id'),
  role = COLAESCE(sqlc.narg('role'), role)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteMembershipByID :exec
DELETE FROM memberships
WHERE id = $1;