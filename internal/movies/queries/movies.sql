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

-- name: UpdateMovie :one
UPDATE movies
SET
    title = $2,
    genres = $3,
    year = $4,
    rating = $5,
    status = $6,
    comment = $7,
    poster_url = CASE
        WHEN title = $2 AND year = $4
        THEN poster_url
        ELSE ''
    END,
    is_validated = CASE
        WHEN title = $2 AND year = $4
        THEN is_validated
        ELSE FALSE
    END
WHERE id = $1
RETURNING *;