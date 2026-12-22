// Package movies содержит модель фильма, валидацию, работу с БД и HTTP-хендлеры
// эндпоинтов /api/movies.
package movies

import (
	"errors"
	"time"
)

// Статусы фильма. В API и в БД хранятся английские коды.
const (
	StatusWatched    = "watched"     // посмотрел
	StatusPlanned    = "planned"     // запланировал
	StatusInProgress = "in progress" // в процессе просмотра
)

// Ограничения полей (см. terms_of_reference.md, раздел 4).
const (
	MaxTitleLen   = 200
	MaxCommentLen = 1000
	MaxQueryLen   = 200
	MinYear       = 1895
	MinRating     = 1
	MaxRating     = 10
	// Для статуса «запланировал» допускается год до текущего + 2.
	PlannedYearsAhead = 2
)

// Genres — фиксированный список жанров (раздел 5: отдельной таблицы нет).
var Genres = []string{
	"драма",
	"комедия",
	"фантастика",
	"триллер",
	"ужасы",
	"боевик",
	"мелодрама",
	"детектив",
	"криминал",
	"приключения",
	"фэнтези",
	"анимация",
	"документальный",
	"военный",
}

// IsValidGenre сообщает, есть ли жанр в фиксированном списке.
func IsValidGenre(g string) bool {
	for _, known := range Genres {
		if known == g {
			return true
		}
	}
	return false
}

// Movie — фильм в ответах API.
type Movie struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Genres      []string  `json:"genres"`
	Year        int       `json:"year"`
	Rating      *int      `json:"rating"`
	Status      string    `json:"status"`
	Comment     string    `json:"comment"`
	AddedAt     time.Time `json:"created_at"`
	PosterURL   string    `json:"poster_url"`
	IsValidated bool      `json:"is_validated"`
}

var ErrNotFound = errors.New("movie not found")
var ErrAlreadyExists = errors.New("movie already in database")
