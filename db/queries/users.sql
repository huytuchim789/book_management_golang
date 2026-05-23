-- name: CreateUser :exec
INSERT INTO users (id) VALUES (?);

-- name: GetUser :one
SELECT id FROM users WHERE id = ?;
