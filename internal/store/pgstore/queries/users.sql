-- name: CreateUser :one
INSERT INTO users ("first_name", "last_name", "biography")
VALUES ($1, $2, $3)
    RETURNING id;

-- name: GetUserById :one
SELECT
    id,
    first_name,
    last_name,
    biography
    from users
    where id = $1;

-- name: GetAllUsers :many
SELECT
    id,
    first_name,
    last_name,
    biography
    FROM users
    ORDER BY id;

-- name: UpdateUser :exec
UPDATE users
    SET first_name = $2,
        last_name = $3,
        biography = $4
    WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;