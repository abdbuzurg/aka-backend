-- name: CreateUser :one
INSERT INTO users(
  name,
  username,
  password
) VALUES (
  $1, $2, $3
) RETURNING *;

-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE username = $1
LIMIT 1;

-- name: CheckUserExistsByUsername :one
SELECT EXISTS (
  SELECT 1 
  FROM users 
  WHERE username = $1
) as exists;

-- name: UpdateUser :one
UPDATE users
SET 
  name = COALESCE(sqlc.narg('name'), name),
  username = COALESCE(sqlc.narg('username'), username),
  password = COALESCE(sqlc.narg('password'), password)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users
WHERE id = $1;