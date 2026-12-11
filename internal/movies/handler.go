package movies

import (
	"cinema-catalogue/internal/movieapi"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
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

// GET /api/movies?genre=&status=&q=&sort=
//
//	genre  — жанр из списка (необязательно)
//	status — watched | planned | all (по умолчанию all)
//	q      — подстрока названия, без учёта регистра (необязательно)
//	sort   — asc | desc (по умолчанию desc, по пользовательской оценке)
//
// Ответ: {"items": [...], "count": N}, где count — число фильмов в выборке.
func (h *Handler) list(c *gin.Context) {
	fields := FieldErrors{}
	var p ListParams

	if g := c.Query("genre"); g != "" {
		if IsValidGenre(g) {
			p.Genre = g
		} else {
			fields["genre"] = "выберите жанр из списка"
		}
	}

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

	switch s := c.DefaultQuery("sort", "desc"); s {
	case "asc", "desc":
		p.Sort = s
	default:
		fields["sort"] = "допустимые значения: asc, desc"
	}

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

// POST /api/movies
// Тело: {"title", "genre", "year", "rating", "status", "comment"}.
// Ответ: 201 и созданный фильм; ошибки ввода — 400 с полями.
func (h *Handler) create(c *gin.Context) {
	var in MovieInput
	fields := FieldErrors{}

	if err := json.NewDecoder(c.Request.Body).Decode(&in); err != nil {
		// Неверный тип значения (например, "rating": 7.5 или "year": "2000")
		// не останавливает разбор: поле помечается ошибкой, остальные проверяются.
		var typeErr *json.UnmarshalTypeError

		if !errors.As(err, &typeErr) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_json",
				"message": "тело запроса должно быть корректным JSON",
			})
			return
		}

		field := typeErr.Field

		if field == "" {
			field = "body"
		}

		fields[field] = "неверный тип значения"
	}

	now := h.now()
	newMovie, validationErrs := in.ValidateUserInput(now)

	for name, msg := range validationErrs {
		if _, already := fields[name]; !already {
			fields[name] = msg
		}
	}

	if len(fields) > 0 {
		respondValidation(c, fields)
		return
	}

	if !in.ConfirmationStatus {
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
		errorType = "film_not_found"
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

	var in MovieInput
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&in)
	var typeErr *json.UnmarshalTypeError

	if errors.As(err, &typeErr) && typeErr.Field != "" {
		respondValidation(c, FieldErrors{typeErr.Field: "неверный тип значения"})
		return
	}

	if err != nil || dec.Decode(new(json.RawMessage)) != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json", "message": "ожидается один JSON-объект с полями формы"})
		return
	}

	data, fields := in.ValidateUserInput(h.now())

	if len(fields) > 0 {
		respondValidation(c, fields)
		return
	}

	m, err := h.repo.Update(c.Request.Context(), id, data)
	respondMovie(c, m, err)
}
