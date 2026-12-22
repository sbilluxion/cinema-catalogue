BEGIN;

ALTER TABLE movies ALTER COLUMN rating DROP NOT NULL;

UPDATE movies
SET rating = NULL
WHERE status = 'planned' AND rating IS NOT NULL;

ALTER TABLE movies
    DROP CONSTRAINT IF EXISTS movies_rating_by_status,
    ADD CONSTRAINT movies_rating_by_status CHECK (
        (status in ('planned', 'in progress') AND rating IS NULL)
        OR (status = 'watched' AND rating IS NOT NULL)
    );

COMMIT;
