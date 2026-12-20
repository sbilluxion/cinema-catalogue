BEGIN;

CREATE TABLE IF NOT EXISTS movies(
    id  BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL CHECK(char_length(trim(title)) > 0),
    genres TEXT[] NOT NULL,
    year INT NOT NULL CHECK(year >= 1895),
    rating INT NOT NULL CHECK(rating BETWEEN 1 AND 10),
    status TEXT NOT NULL CHECK (status IN('watched', 'planned', 'in progress')),
    comment VARCHAR(1000) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    poster_url TEXT NOT NULL DEFAULT '',
    is_validated BOOL NOT NULL DEFAULT FALSE
);

DO $$
BEGIN
    IF EXISTS (
        SELECT FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'movies' AND column_name = 'genre'
    ) THEN
        DROP INDEX IF EXISTS idx_movies_genre;
        ALTER TABLE movies DROP CONSTRAINT IF EXISTS movies_genre_check;
        ALTER TABLE movies RENAME COLUMN genre TO genres;
        ALTER TABLE movies ALTER COLUMN genres TYPE TEXT[] USING ARRAY[genres];
    END IF;
END $$;

CREATE OR REPLACE FUNCTION valid_movie_genres(values_in TEXT[])
RETURNS BOOLEAN LANGUAGE SQL IMMUTABLE STRICT AS $$
    SELECT array_ndims(values_in) = 1 AND cardinality(values_in) > 0
       AND cardinality(values_in) = (
           SELECT count(DISTINCT genre) FROM unnest(values_in) AS g(genre)
           WHERE trim(genre) <> ''
       );
$$;

ALTER TABLE movies
    DROP CONSTRAINT IF EXISTS movies_genres_check,
    ADD CONSTRAINT movies_genres_check CHECK (valid_movie_genres(genres));

CREATE INDEX IF NOT EXISTS idx_movies_genres ON movies USING GIN (genres);
CREATE INDEX IF NOT EXISTS idx_movies_status ON movies (status);
CREATE INDEX IF NOT EXISTS idx_movies_rating ON movies (rating DESC, id DESC);
CREATE UNIQUE INDEX idx_movies_unique_title_year ON movies (LOWER(TRIM(title)), year);

COMMIT;
