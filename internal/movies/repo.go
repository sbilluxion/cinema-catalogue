package movies

import (
	"cinema-catalogue/internal/database/db"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func isDublicateMovie(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "idx_movies_unique_title_year"
}

// Repo — доступ к таблице movies. Все значения от пользователя передаются
// параметрами ($1, $2, ...), в SQL-строку подставляются только свои константы.
type Repo struct {
	queries *db.Queries
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// ListParams — уже проверенные параметры выборки.
type ListParams struct {
	Genres []string
	Status string // "" — все статусы
	Query  string // "" — без поиска по названию
	Sort   RatingSort
	Limit  int
	Offset int64
}

// likeEscaper экранирует символы LIKE, чтобы ввод "%" и "_" искался буквально.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// List возвращает одну страницу и общее число фильмов после фильтрации.
func (r *Repo) List(ctx context.Context, p ListParams) ([]Movie, int, error) {
	var (
		where []string
		args  []any
	)

	if len(p.Genres) > 0 {
		args = append(args, p.Genres)
		where = append(where, fmt.Sprintf("genres && $%d::text[]", len(args)))
	}
	if p.Status != "" {
		args = append(args, p.Status)
		where = append(where, fmt.Sprintf("status = $%d", len(args)))
	}
	if p.Query != "" {
		args = append(args, "%"+likeEscaper.Replace(p.Query)+"%")
		where = append(where, fmt.Sprintf(`title ILIKE $%d ESCAPE '\'`, len(args)))
	}

	order, err := p.Sort.orderBy()
	if err != nil {
		return nil, 0, err
	}

	from := " FROM movies"
	if len(where) > 0 {
		from += " WHERE " + strings.Join(where, " AND ")
	}
	query := "SELECT " + movieColumns + ", COUNT(*) OVER ()" + from +
		" ORDER BY " + order + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)

	rows, err := r.pool.Query(ctx, query, append(args, p.Limit, p.Offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list movies: %w", err)
	}
	defer rows.Close()

	items := make([]Movie, 0)
	total := 0
	for rows.Next() {
		var (
			m        Movie
			rowCount int64
		)
		if err := rows.Scan(&m.ID, &m.Title, &m.Genres, &m.Year, &m.Rating,
			&m.Status, &m.Comment, &m.AddedAt, &m.PosterURL,
			&m.IsValidated, &rowCount); err != nil {
			return nil, 0, fmt.Errorf("scan movie: %w", err)
		}
		m.AddedAt = m.AddedAt.UTC()
		total = int(rowCount)
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate movies: %w", err)
	}

	// За последней страницей нет строки, из которой можно прочитать COUNT(*) OVER ().
	if len(items) == 0 && p.Offset > 0 {
		if err := r.pool.QueryRow(ctx, "SELECT COUNT(*)"+from, args...).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("count movies: %w", err)
		}
	}
	return items, total, nil
}

// Create сохраняет фильм и возвращает его с присвоенным id и датой добавления.
// Дата добавления проставляется сервером в UTC.
func (r *Repo) Create(ctx context.Context, in NewMovie, now time.Time) (Movie, error) {
	m := Movie{
		Title:       in.Title,
		Genres:      in.Genres,
		Year:        in.Year,
		Rating:      in.Rating,
		Status:      in.Status,
		Comment:     in.Comment,
		AddedAt:     now.UTC(),
		PosterURL:   in.PosterURL,
		IsValidated: in.IsValidated,
	}

	err := r.pool.QueryRow(ctx,
		`INSERT INTO movies (title, genres, year, rating, status, comment, created_at, poster_url, is_validated)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id`,
		m.Title, m.Genres, m.Year, m.Rating, m.Status, m.Comment, m.AddedAt, m.PosterURL, m.IsValidated,
	).Scan(&m.ID)

	if isDublicateMovie(err) {
		return Movie{}, ErrAlreadyExists
	}

	if err != nil {
		return Movie{}, fmt.Errorf("insert movie: %w", err)
	}
	return m, nil
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(
		ctx,
		`DELETE FROM movies
		WHERE id = $1`,
		id,
	)

	if err != nil {
		return fmt.Errorf("delete movie: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

const movieColumns = "id, title, genres, year, rating, status, comment, created_at, poster_url, is_validated"

func scanMovie(row pgx.Row) (Movie, error) {
	var m Movie
	err := row.Scan(&m.ID, &m.Title, &m.Genres, &m.Year, &m.Rating, &m.Status, &m.Comment, &m.AddedAt, &m.PosterURL, &m.IsValidated)
	if errors.Is(err, pgx.ErrNoRows) {
		return Movie{}, ErrNotFound
	}
	if err != nil {
		return Movie{}, err
	}
	m.AddedAt = m.AddedAt.UTC()
	return m, nil
}

func (r *Repo) Get(ctx context.Context, id int64) (Movie, error) {
	return scanMovie(r.pool.QueryRow(ctx, "SELECT "+movieColumns+" FROM movies WHERE id=$1", id))
}

func (r *Repo) Update(ctx context.Context, id int64, in NewMovie) (Movie, error) {
	return scanMovie(r.pool.QueryRow(ctx, `UPDATE movies SET
        title=$2::text,
        genres=$3,
        year=$4,
        rating=$5,
        status=$6,
        comment=$7,
        poster_url=CASE
            WHEN title=$2::text AND year=$4 THEN poster_url
            ELSE ''
        END,
        is_validated=CASE
            WHEN title=$2::text AND year=$4 THEN is_validated
            ELSE FALSE
        END
        WHERE id=$1
        RETURNING `+movieColumns,
		id, in.Title, in.Genres, in.Year,
		in.Rating, in.Status, in.Comment))
}
