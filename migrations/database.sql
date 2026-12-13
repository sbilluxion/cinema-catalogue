CREATE TABLE IF NOT EXISTS movies(
    id  BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL CHECK(char_length(trim(title)) > 0),
    genre TEXT NOT NULL CHECK(char_length(trim(genre)) > 0),
    year INT NOT NULL CHECK(year >= 1895),
    rating INT NOT NULL CHECK(rating BETWEEN 1 AND 10),
    status TEXT NOT NULL CHECK (status IN('watched', 'planned')),
    comment VARCHAR(1000) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    poster_url TEXT NOT NULL DEFAULT '',
    is_validated BOOL NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_movies_genre ON movies (genre);
CREATE INDEX IF NOT EXISTS idx_movies_status ON movies (status);
CREATE INDEX IF NOT EXISTS idx_movies_rating ON movies (rating DESC, id DESC);