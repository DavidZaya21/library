-- name: CreateBook :one
INSERT INTO books ( name, author, year) VALUES ($1, $2, $3) RETURNING  *;

-- name: GetBook :many
SELECT * from books;