package movies

import (
	"cinema-catalogue/internal/movieapi"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// Handler — HTTP-слой эндпоинтов /api/movies.
type Handler struct {
	repo     *Repo
	searcher *movieapi.MovieSearcher
	now      func() time.Time
}

func NewHandler(repo *Repo, searcher *movieapi.MovieSearcher) *Handler {
	return &Handler{repo: repo, searcher: searcher, now: func() time.Time { return time.Now().UTC() }}
}

// Register подключает маршруты к группе (например, /api).
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/movies", h.list)
	rg.POST("/movies", h.create)
	rg.GET("/genres", h.genres)
	rg.GET("/movies/:id", h.getMovie)
	rg.PUT("/movies/:id", h.updateMovie)
	rg.DELETE("/movies/:id", h.delete)
}

func genreFilter(query url.Values, fields FieldErrors) []string {
	var genres []string
	for _, key := range []string{"genre", "genres"} {
		for _, value := range query[key] {
			if value == "" {
				continue
			}
			for _, part := range strings.Split(value, ",") {
				genre := strings.TrimSpace(part)
				if !IsValidGenre(genre) {
					fields[key] = "выберите жанры из списка"
					continue
				}
				if !slices.Contains(genres, genre) {
					genres = append(genres, genre)
				}
			}
		}
	}
	return genres
}

// GET /api/movies?genre=&status=&q=&sort=
//
//	status — watched | planned | all (по умолчанию all)
//	q      — подстрока названия, без учёта регистра (необязательно)
//	sort   — asc | desc (по умолчанию desc, по пользовательской оценке)
//
// Ответ: {"items": [...], "count": N}, где count — число фильмов в выборке.
func (h *Handler) list(c *gin.Context) {
	fields := FieldErrors{}
	query := c.Request.URL.Query()
	p := ListParams{Genres: genreFilter(query, fields)}

	switch s := c.DefaultQuery("status", "all"); s {
	case "all":
		// без фильтра по статусу
	case StatusWatched, StatusPlanned:
		p.Status = s
	default:
		fields["status"] = "допустимые значения: all, watched, planned"
	}

	q := strings.TrimSpace(c.Query("q"))

	if utf8.RuneCountInString(q) > MaxQueryLen {
		fields["q"] = fmt.Sprintf("не более %d символов", MaxQueryLen)
	} else {
		p.Query = q
	}

	sort, err := parseRatingSort(query["sort"])
	if err != nil {
		fields["sort"] = err.Error()
	}
	p.Sort = sort

	if len(fields) > 0 {
		respondValidation(c, fields)
		return
	}

	items, count, err := h.repo.List(c.Request.Context(), p)

	if err != nil {
		respondInternal(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items, "count": count})
}

func readMovieInput(c *gin.Context, now time.Time) (NewMovie, bool, bool) {
	var in MovieInput
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&in)
	var typeErr *json.UnmarshalTypeError
	if (err != nil && !errors.As(err, &typeErr)) || dec.Decode(new(json.RawMessage)) != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json", "message": "ожидается один JSON-объект с полями формы"})
		return NewMovie{}, false, false
	}

	data, fields := in.ValidateUserInput(now)
	if typeErr != nil {
		field := typeErr.Field

		if field == "" {
			field = "body"
		}

		fields[field] = "неверный тип значения"
	}
	if len(fields) > 0 {
		respondValidation(c, fields)
		return NewMovie{}, false, false
	}
	return data, in.ConfirmationStatus, true
}

// POST /api/movies
// Ответ: 201 и созданный фильм; ошибки ввода — 400 с полями.
func (h *Handler) create(c *gin.Context) {
	now := h.now()
	newMovie, confirmed, ok := readMovieInput(c, now)
	if !ok {
		return
	}
  
  if !confirmed {
    err := newMovie.ValidateFilm(c.Request.Context(), h.searcher)

    if err != nil {
        requestUserConfirmation(c, err)
        return
    }
  }
  
	m, err := h.repo.Create(c.Request.Context(), newMovie, now)

	if err != nil {
		respondInternal(c, err)
		return
	}

	c.JSON(http.StatusCreated, m)
}

func (h *Handler) genres(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"items": Genres, "count": len(Genres)})
}

func (h *Handler) delete(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)

	if err != nil {
		respondValidationDelete(ctx, err)
		return
	} else if id <= 0 {
		respondValidationDelete(ctx, fmt.Errorf("wrong id: %d", id))
		return
	}

	err = h.repo.Delete(ctx.Request.Context(), id)

	if errors.Is(err, ErrNotFound) {
		respondNotFound(ctx)
		return
	} else if err != nil {
		respondInternal(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"deleted": true})
}

func respondValidation(c *gin.Context, fields FieldErrors) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error":  "validation_error",
		"fields": fields,
	})
}

func respondValidationDelete(ctx *gin.Context, err error) {
	ctx.JSON(http.StatusBadRequest, gin.H{
		"error":   "validation_error",
		"message": err.Error(),
	})
}

func respondInternal(c *gin.Context, err error) {
	// Детали ошибки — только в лог; клиенту не отдаём внутренности БД.
	log.Printf("movies: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{
		"error":   "internal_error",
		"message": "внутренняя ошибка сервера",
	})
}

func respondNotFound(ctx *gin.Context) {
	ctx.JSON(http.StatusNotFound, gin.H{
		"error":   "not_found",
		"message": "фильм не найден",
	})
}

func movieID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		respondValidation(c, FieldErrors{"id": "ожидается положительное целое число"})
		return 0, false
	}

	return id, true
}

func respondMovie(c *gin.Context, m Movie, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		respondNotFound(c)
	case err != nil:
		respondInternal(c, err)
	default:
		c.JSON(http.StatusOK, m)
	}
}

// requestUserConfirmation requests user confirmation to add film without confirmation
func requestUserConfirmation(ctx *gin.Context, err error) {
	errorType := "api_unavailable"
	message := "Не удалось проверить существование фильма. Добавить без проверки?"

	if errors.Is(err, movieapi.ErrMovieNotFound) {
		errorType = "not_found"
		message = "Не удалось подтвердить существование такого фильма. Вы уверены, что хотите его добавить?"
	}

	ctx.JSON(http.StatusConflict, gin.H{
		"error":   errorType,
		"message": message,
	})
}

func (h *Handler) getMovie(c *gin.Context) {
	id, ok := movieID(c)

	if !ok {
		return
	}

	m, err := h.repo.Get(c.Request.Context(), id)
	respondMovie(c, m, err)
}

// PUT заменяет все редактируемые поля. Пропущенный комментарий очищается.
func (h *Handler) updateMovie(c *gin.Context) {
	id, ok := movieID(c)

	if !ok {
		return
	}
	data, _, ok := readMovieInput(c, h.now())
	if !ok {
		return
	}

	m, err := h.repo.Update(c.Request.Context(), id, data)
	respondMovie(c, m, err)
}
