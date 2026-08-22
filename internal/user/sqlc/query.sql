-- name: GetUserByEmail :one
SELECT id,firstname,lastname, email, password FROM users WHERE email = $1;

-- name: CreateUser :one
INSERT INTO users(firstname, lastname, email, password)
VALUES ($1, $2, $3, $4)
RETURNING id;
