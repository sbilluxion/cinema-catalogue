WITH demo(title, year, genres, rating, poster_url, is_validated, days_ago) AS (
    VALUES
    ('Game of Thrones', 2011, ARRAY['драма', 'фэнтези'], 10,
     'https://m.media-amazon.com/images/M/MV5BNGYxOGJkMjItZjVkZC00OGEzLWExNjktOTZmNGZhZmRlMTk2XkEyXkFqcGc@._V1_QL75_UX380_CR0,0,380,562_.jpg', TRUE, 23),
    ('Kingsman', 2015, ARRAY['комедия'], NULL,
     '', TRUE, 22),
    ('Escape from New York', 1981, ARRAY['боевик', 'приключения', 'фантастика'], NULL,
     'https://m.media-amazon.com/images/M/MV5BMTUzMTY0Nzg0MV5BMl5BanBnXkFtZTgwMDU3MzQxMDE@._V1_QL75_UX380_CR0,9,380,562_.jpg', TRUE, 21),
    ('I Am Legend', 2007, ARRAY['драма', 'ужасы', 'фантастика'], 7,
     'https://m.media-amazon.com/images/M/MV5BMGE1OWZkZmItNmVhMC00YzAxLTgxOTctNjg3NWExM2RmOWJkXkEyXkFqcGc@._V1_QL75_UX380_CR0,0,380,562_.jpg', TRUE, 20),
    ('Брат', 1997, ARRAY['криминал', 'драма'], 9,
     '', FALSE, 19),
    ('Harry Potter and the Deathly Hallows: Part 2', 2011, ARRAY['приключения', 'фэнтези'], 8,
     'https://m.media-amazon.com/images/M/MV5BOTA1Mzc2N2ItZWRiNS00MjQzLTlmZDQtMjU0NmY1YWRkMGQ4XkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg', TRUE, 18),
    ('The Shawshank Redemption', 1994, ARRAY['драма'], 10,
     'https://m.media-amazon.com/images/M/MV5BMDAyY2FhYjctNDc5OS00MDNlLThiMGUtY2UxYWVkNGY2ZjljXkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg', TRUE, 17),
    ('Back to the Future', 1985, ARRAY['приключения', 'комедия', 'фантастика'], 9,
     'https://m.media-amazon.com/images/M/MV5BZmM3ZjE0NzctNjBiOC00MDZmLTgzMTUtNGVlOWFlOTNiZDJiXkEyXkFqcGc@._V1_QL75_UX380_CR0,14,380,562_.jpg', TRUE, 16),
    ('Паприка', 2006, ARRAY['анимация', 'фантастика'], NULL,
     '', FALSE, 15),
    ('Léon: The Professional', 1994, ARRAY['боевик', 'криминал', 'драма'], NULL,
     'https://m.media-amazon.com/images/M/MV5BNGRkYTNhOWQtYmI0Ni00MjZhLWJmMzAtMTA2Mjg4NGNiNDU0XkEyXkFqcGc@._V1_QL75_UX380_CR0,2,380,562_.jpg', TRUE, 14),
    ('Shine', 1996, ARRAY['драма'], NULL,
     'https://m.media-amazon.com/images/M/MV5BODZlMjRmN2UtZmY1Yi00YjhjLTg4OTAtZmQxNWMwZTY5YjI4XkEyXkFqcGc@._V1_SX300.jpg', TRUE, 13),
    ('Spider Man: Lost Cause', 2014, ARRAY['боевик', 'приключения', 'комедия'], 4,
     'https://m.media-amazon.com/images/M/MV5BZGQzZjY1MGItYmVjZS00ZmFkLWIwYzYtZDg4ODBjYzE5NzU2XkEyXkFqcGc@._V1_QL75_UY562_CR22,0,380,562_.jpg', TRUE, 12),
    ('Москва слезам не верит', 1979, ARRAY['мелодрама', 'драма'], 8,
     '', FALSE, 11),
    ('Batman: The Dark Knight Returns, Part 1', 2012, ARRAY['анимация', 'боевик', 'криминал', 'драма', 'триллер'], NULL,
     'https://m.media-amazon.com/images/M/MV5BMzIxMDkxNDM2M15BMl5BanBnXkFtZTcwMDA5ODY1OQ@@._V1_SX300.jpg', TRUE, 10),
    ('The Lord of the Rings: The Two Towers', 2002, ARRAY['приключения', 'драма', 'фэнтези'], 9,
     'https://m.media-amazon.com/images/M/MV5BMGQxMDdiOWUtYjc1Ni00YzM1LWE2NjMtZTg3Y2JkMjEzMTJjXkEyXkFqcGc@._V1_QL75_UX380_CR0,14,380,562_.jpg', TRUE, 9),
    ('Interstellar', 2014, ARRAY['приключения', 'фантастика'], 10,
     'https://m.media-amazon.com/images/M/MV5BYzdjMDAxZGItMjI2My00ODA1LTlkNzItOWFjMDU5ZDJlYWY3XkEyXkFqcGc@._V1_QL75_UX380_CR0,0,380,562_.jpg', TRUE, 8),
    ('Остров проклятых', 2010, ARRAY['детектив', 'триллер'], NULL,
     '', FALSE, 7),
    ('Jojo Rabbit', 2019, ARRAY['комедия', 'драма', 'военный'], 8,
     'https://m.media-amazon.com/images/M/MV5BYmFmNmUyMjYtZTFjNS00OWQyLThhZmMtMGZkYTQ3YjY0ZDQ1XkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg', TRUE, 6),
    ('Edge of Tomorrow', 2014, ARRAY['боевик', 'приключения', 'фантастика'], NULL,
     'https://m.media-amazon.com/images/M/MV5BMTc5OTk4MTM3M15BMl5BanBnXkFtZTgwODcxNjg3MDE@._V1_QL75_UX380_CR0,0,380,562_.jpg', TRUE, 5),
    ('Ночной дозор', 2004, ARRAY['фэнтези', 'боевик'], 7,
     '', FALSE, 4),
    ('Kingsman: The Secret Service', 2015, ARRAY['боевик', 'приключения', 'комедия'], 8,
     'https://m.media-amazon.com/images/M/MV5BODk1MTYwNTAtYmI5Zi00OWYyLWE0MzQtOWE4NDIxZmU2MjMwXkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg', TRUE, 3),
    ('Harry Potter and the Sorcerer''s Stone', 2001, ARRAY['приключения', 'фэнтези'], NULL,
     'https://m.media-amazon.com/images/M/MV5BNTU1MzgyMDMtMzBlZS00YzczLThmYWEtMjU3YmFlOWEyMjE1XkEyXkFqcGc@._V1_QL75_UY562_CR1,0,380,562_.jpg', TRUE, 2),
    ('Человек с киноаппаратом', 1929, ARRAY['документальный'], NULL,
     '', FALSE, 1),
    ('Kick-Ass', 2010, ARRAY['боевик', 'комедия', 'криминал'], 7,
     'https://m.media-amazon.com/images/M/MV5BMTMzNzEzMDYxM15BMl5BanBnXkFtZTcwMTc0NTMxMw@@._V1_QL75_UX380_CR0,0,380,562_.jpg', TRUE, 0)
    ('Twilight', 2008, ARRAY['драма', 'фэнтези', 'мелодрама'], 1,
     'https://m.media-amazon.com/images/M/MV5BMTQ2NzUxMTAxN15BMl5BanBnXkFtZTcwMzEyMTIwMg@@._V1_QL75_UX380_CR0,0,380,562_.jpg', TRUE, 26),
    
    ('The Matrix', 1999, ARRAY['боевик', 'фантастика'], 10,
     'https://m.media-amazon.com/images/M/MV5BN2NmN2VhMTQtMDNiOS00NDlhLTliMjgtODE2ZTY0ODQyNDRhXkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg', TRUE, 25),
    
    ('The Matrix Reloaded', 2003, ARRAY['боевик', 'фантастика'], 8,
     'https://m.media-amazon.com/images/M/MV5BNjAxYjkxNjktYTU0YS00NjFhLWIyMDEtMzEzMTJjMzRkMzQ1XkEyXkFqcGc@._V1_QL75_UX380_CR0,4,380,562_.jpg', TRUE, 24),
)
INSERT INTO movies (title, year, genres, rating, status, comment, poster_url, is_validated, created_at)
SELECT d.title, d.year, d.genres, d.rating,
       CASE WHEN d.rating IS NULL THEN 'planned' ELSE 'watched' END,
       '', d.poster_url, d.is_validated, now() - d.days_ago * interval '1 day'
FROM demo d
WHERE NOT EXISTS (
    SELECT 1 FROM movies m
    WHERE lower(trim(m.title)) = lower(d.title) AND m.year = d.year
)
ORDER BY d.days_ago DESC;