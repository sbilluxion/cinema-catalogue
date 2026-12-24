package movies

import (
	"cinema-catalogue/internal/movieapi"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const pageSize = 20

type ListInput struct {
	Genres []string
	Status string
	Query  string
	Sort   []string
	Page   []string
}

type Repository interface {
	List(ctx context.Context, p ListParams) ([]Movie, int, error)
	Get(ctx context.Context, id int64) (Movie, error)
	Create(ctx context.Context, in NewMovie, now time.Time) (Movie, error)
	Update(ctx context.Context, id int64, in NewMovie) (Movie, error)
	Delete(ctx context.Context, id int64) error
}

type Searcher interface {
	FindMovie(ctx context.Context, movieName string, movieYear int) (movieapi.MovieData, error)
}

type Service struct {
	repo     Repository
	searcher Searcher
	now      func() time.Time
}

func NewService(repo Repository, searcher Searcher) *Service {
	return &Service{
		repo:     repo,
		searcher: searcher,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// ValidateFilm update movieData with api validated fields
func validateFilm(ctx context.Context, searcher Searcher, movieData *NewMovie) error {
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

func (s *Service) Create(ctx context.Context, in MovieInput) (Movie, error) {
	now := s.now()
	movie, err := in.ValidateUserInput(now)

	if err != nil {
		return Movie{}, fmt.Errorf("validate movie input: %w", err)
	}

	if !in.ConfirmationStatus {
		err := validateFilm(ctx, s.searcher, &movie)

		if err != nil {
			if errors.Is(err, movieapi.ErrMovieNotFound) {
				return Movie{}, fmt.Errorf(
					"%w: %w",
					errMovieNotConfirmed,
					err,
				)
			}

			return Movie{}, fmt.Errorf(
				"%w: %w",
				errValidationUnavailable,
				err,
			)
		}
	}

	m, err := s.repo.Create(ctx, movie, now)

	if err != nil {
		return Movie{}, fmt.Errorf("creation failed: %w", err)
	}

	return m, nil
}

func (s *Service) Update(ctx context.Context, in MovieInput, id int64) (Movie, error) {
	now := s.now()
	movie, err := in.ValidateUserInput(now)

	if err != nil {
		return Movie{}, fmt.Errorf("validate movie input: %w", err)
	}

	m, err := s.repo.Update(ctx, id, movie)

	if err != nil {
		return Movie{}, fmt.Errorf("update error: %w", err)
	}

	return m, nil
}

func (s *Service) Get(ctx context.Context, id int64) (Movie, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (in ListInput) validateListInput() (ListParams, error) {
	fields := FieldErrors{}
	p := ListParams{Limit: pageSize}

	switch len(in.Page) {
	case 0:
		// Без параметра page выдаём первую страницу.
	case 1:
		page, err := strconv.ParseUint(in.Page[0], 10, 32)
		if err != nil || page == 0 {
			fields["page"] = "ожидается положительное целое число"
		} else {
			p.Offset = (int64(page) - 1) * pageSize
		}
	default:
		fields["page"] = "укажите параметр page только один раз"
	}

	for _, value := range in.Genres {
		if !IsValidGenre(value) {
			fields["genres"] = "выберите жанры из списка"
			break
		}
	}

	p.Genres = in.Genres

	switch s := in.Status; s {
	case "all":
		// без фильтра по статусу
	case StatusWatched, StatusPlanned, StatusInProgress:
		p.Status = s
	default:
		fields["status"] = "допустимые значения: all, watched, planned, in progress"
	}

	q := strings.TrimSpace(in.Query)

	if utf8.RuneCountInString(q) > MaxQueryLen {
		fields["q"] = fmt.Sprintf("не более %d символов", MaxQueryLen)
	} else {
		p.Query = q
	}

	sort, err := parseRatingSort(in.Sort)
	if err != nil {
		fields["sort"] = err.Error()
	}
	p.Sort = sort

	if len(fields) > 0 {
		return ListParams{}, fields
	}

	return p, nil
}

func (s *Service) List(ctx context.Context, in ListInput) ([]Movie, int, error) {
	params, err := in.validateListInput()

	if err != nil {
		return []Movie{}, 0, fmt.Errorf("input validation: %w", err)
	}

	items, count, err := s.repo.List(ctx, params)

	if err != nil {
		return []Movie{}, 0, fmt.Errorf("repo list: %w", err)
	}

	return items, count, nil
}
