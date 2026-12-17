-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (
  name, email, passwordHash
) VALUES (
  $1, $2, $3
)
RETURNING id;

-- name: GetUserTodos :many
SELECT * FROM todos WHERE userId = $1 OFFSET $2 LIMIT $3;

-- name: CreateTodo :one
INSERT INTO todos (
    title, description, userId
) VALUES (
    $1, $2, $3
)
RETURNING id, title, description;

-- name: UpdateTodo :one
UPDATE todos
SET title = $1, description = $2
WHERE userId = $3 AND id = $4
RETURNING id, title, description;

-- name: DeleteTodo :exec
DELETE FROM todos
WHERE id = $1 AND userId = $2;

