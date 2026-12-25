-- name: CreateMovie :one
INSERT INTO movies (
    title,
    genres,
    year,
    rating,
    status,
    comment,
    created_at,
    poster_url,
    is_validated
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetMovie :one
SELECT *
FROM movies
WHERE id = $1;

-- name: DeleteMovie :execrows
DELETE FROM movies
WHERE id = $1;