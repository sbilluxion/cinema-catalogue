package movies

import (
	"cinema-catalogue/internal/movieapi"
	"context"
	"errors"
	"fmt"
	"time"
)

var errConfirmationRequired = errors.New("require for confirmation")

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
			return Movie{}, fmt.Errorf("%w: %w", errConfirmationRequired, err)
		}
	}

	m, err := s.repo.Create(ctx, movie, now)

	if err != nil {
		return Movie{}, fmt.Errorf("creation failed: %w", err)
	}

	return m, nil
}

func (s *Service) Update(ctx context.Context, )