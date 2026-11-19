-- Схема таблицы фильмов.
-- Применить: psql "$DATABASE_URL" -f migrations/001_init.sql
--
-- Важно: для регистронезависимого поиска по кириллице (ILIKE) база должна
-- использовать UTF-8 с локалью, у которой работает lower(), например
-- ru_RU.UTF-8 или en_US.UTF-8. При локали C регистр кириллицы не меняется.

CREATE TABLE IF NOT EXISTS movies (
    id       BIGSERIAL     PRIMARY KEY,
    title    VARCHAR(200)  NOT NULL CHECK (char_length(btrim(title)) > 0),
    genre    VARCHAR(50)   NOT NULL,
    year     INTEGER       NOT NULL,
    rating   SMALLINT      NOT NULL CHECK (rating BETWEEN 1 AND 10),
    status   VARCHAR(10)   NOT NULL CHECK (status IN ('watched', 'planned')),
    comment  VARCHAR(1000) NOT NULL DEFAULT '',
    added_at TIMESTAMPTZ   NOT NULL
);
