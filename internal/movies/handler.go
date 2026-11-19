package movies

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// Handler — HTTP-слой эндпоинтов /api/movies.
type Handler struct {
	repo *Repo
	now  func() time.Time
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

// Register подключает маршруты к группе (например, /api).
func (h *Handler) Register(rg *gin.RouterGroup) {
	rg.GET("/movies", h.list)
	rg.POST("/movies", h.create)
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
	newMovie, validationErrs := in.Validate(now)
	for name, msg := range validationErrs {
		if _, already := fields[name]; !already {
			fields[name] = msg
		}
	}
	if len(fields) > 0 {
		respondValidation(c, fields)
		return
	}

	m, err := h.repo.Create(c.Request.Context(), newMovie, now)
	if err != nil {
		respondInternal(c, err)
		return
	}
	c.JSON(http.StatusCreated, m)
}

func respondValidation(c *gin.Context, fields FieldErrors) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error":  "validation_error",
		"fields": fields,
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
