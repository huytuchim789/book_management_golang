-- name: CreateBook :exec
INSERT INTO books (id, title, author_id, author_name, status, year, score)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetBook :one
SELECT id, title, author_id, author_name, status, year, score
FROM books WHERE id = ?;

-- name: ListBooks :many
SELECT id, title, author_id, author_name, status, year, score
FROM books ORDER BY id;

-- name: UpdateBook :exec
UPDATE books
SET title = ?, author_id = ?, author_name = ?, status = ?, year = ?, score = ?
WHERE id = ?;

-- name: DeleteBook :exec
DELETE FROM books WHERE id = ?;
