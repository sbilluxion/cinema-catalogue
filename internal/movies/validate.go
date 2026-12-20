package movies

import (
	"cinema-catalogue/internal/movieapi"
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// FieldErrors — ошибки валидации по именам полей (ключ — имя поля в JSON).
type FieldErrors map[string]string

// MovieInput — тело запроса POST /api/movies.
// Year и Rating — указатели, чтобы отличать «не передано» от 0.
type MovieInput struct {
	Title              string   `json:"title"`
	Genres             []string `json:"genres"`
	Year               *int     `json:"year"`
	Rating             *int     `json:"rating"`
	Status             string   `json:"status"`
	Comment            string   `json:"comment"`
	ConfirmationStatus bool     `json:"confirmed_unvalidation"`
}

// NewMovie — уже проверенные данные для записи в БД.
type NewMovie struct {
	Title       string
	Genres      []string
	Year        int
	Rating      *int
	Status      string
	Comment     string
	PosterURL   string
	IsValidated bool
}

// ValidateUserInput проверяет входные данные фильма. now — текущее время (UTC),
// от него зависит максимальный год. Возвращает либо данные для записи,
// либо ошибки по полям (пустой набор ошибок означает успех).
func (in MovieInput) ValidateUserInput(now time.Time) (NewMovie, FieldErrors) {
	errs := FieldErrors{}
	out := NewMovie{}

	title := strings.TrimSpace(in.Title)
	switch {
	case title == "":
		errs["title"] = "обязательное поле"
	case utf8.RuneCountInString(title) > MaxTitleLen:
		errs["title"] = fmt.Sprintf("не более %d символов", MaxTitleLen)
	default:
		out.Title = title
	}

	if len(in.Genres) == 0 {
		errs["genres"] = "выберите хотя бы один жанр"
	}
	seen := make(map[string]bool)
	for _, genre := range in.Genres {
		if !IsValidGenre(genre) {
			errs["genres"] = "выберите жанры из списка"
			break
		}
		if seen[genre] {
			errs["genres"] = "жанры не должны повторяться"
			break
		}
		seen[genre] = true
	}
	if errs["genres"] == "" {
		out.Genres = in.Genres
	}

	switch in.Status {
	case StatusWatched, StatusPlanned, StatusInProgress:
		out.Status = in.Status
	default:
		errs["status"] = "допустимые значения: watched, planned, in progress"
	}

	switch {
	case in.Year == nil:
		errs["year"] = "обязательное поле"
	default:
		maxYear := now.Year()
		if out.Status == StatusPlanned {
			maxYear += PlannedYearsAhead
		}
		if *in.Year < MinYear || *in.Year > maxYear {
			errs["year"] = fmt.Sprintf("целое число от %d до %d", MinYear, maxYear)
		} else {
			out.Year = *in.Year
		}
	}

	if out.Status == StatusWatched {
		switch {
		case in.Rating == nil:
			errs["rating"] = "обязательное поле"
		case *in.Rating < MinRating || *in.Rating > MaxRating:
			errs["rating"] = fmt.Sprintf("целое число от %d до %d", MinRating, MaxRating)
		default:
			out.Rating = in.Rating
		}
	}

	comment := strings.TrimSpace(in.Comment)
	if utf8.RuneCountInString(comment) > MaxCommentLen {
		errs["comment"] = fmt.Sprintf("не более %d символов", MaxCommentLen)
	} else {
		out.Comment = comment
	}

	return out, errs
}

// ValidateFilm update movieData with api validated fields
func (movieData *NewMovie) ValidateFilm(ctx context.Context, searcher *movieapi.MovieSearcher) error {
	foundData, err := searcher.FindMovie(ctx, movieData.Title, movieData.Year)
	movieData.PosterURL = ""

	if err != nil {
		movieData.IsValidated = false
		return fmt.Errorf("cannot validate film: %w", err)
	}

	movieData.Title = foundData.Title
	movieData.IsValidated = true

	if foundData.Poster != "N/A" {
		movieData.PosterURL = foundData.Poster
	}

	return nil
}
