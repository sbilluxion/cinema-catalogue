package movies

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestListPageBounds(t *testing.T) {
	for _, tc := range []struct {
		page   []string
		offset int64
	}{
		{nil, 0},
		{[]string{"1"}, 0},
		{[]string{"2"}, 20},
		{[]string{"3"}, 40},
	} {
		input := ListInput{Status: "all", Page: tc.page}
		params, err := input.validateListInput()
		if err != nil || params.Limit != 20 || params.Offset != tc.offset {
			t.Errorf("page=%v: limit=%d offset=%d err=%v", tc.page, params.Limit, params.Offset, err)
		}
	}
}

func TestListRejectsInvalidPage(t *testing.T) {
	router := newTestRouter()
	for _, query := range []string{"page=", "page=0", "page=-1", "page=1.5", "page=abc", "page=1&page=2", "page=18446744073709551615"} {
		rec := doRequest(t, router, http.MethodGet, "/api/movies?"+query, "")
		if rec.Code != http.StatusBadRequest || fieldErrors(t, rec)["page"] == "" {
			t.Errorf("%s: %d %s", query, rec.Code, rec.Body)
		}
	}
}

func TestListPagesPostgres(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("укажите TEST_DATABASE_URL для теста с PostgreSQL")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	// Временная таблица видна только тому соединению, которое её создало.
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	_, err = pool.Exec(t.Context(), `
		CREATE TEMP TABLE movies (LIKE public.movies INCLUDING DEFAULTS);
		INSERT INTO pg_temp.movies (id, title, year, genres, rating, status)
		SELECT n, 'Movie ' || n, 2000, ARRAY['драма'], 8, 'watched'
		FROM generate_series(1, 41) AS n;
		INSERT INTO pg_temp.movies (id, title, year, genres, rating, status)
		VALUES (42, 'Other', 2000, ARRAY['драма'], 8, 'watched'),
		       (43, 'Movie 43', 2000, ARRAY['боевик'], 8, 'watched'),
		       (44, 'Movie 44', 2000, ARRAY['драма'], NULL, 'planned');
	`)
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	NewHandler(NewService(NewRepo(pool), nil)).Register(router.Group("/api"))
	const target = "/api/movies?q=movie&status=watched&genre=драма&sort=asc"
	for _, tc := range []struct {
		query string
		size  int
		first int64
	}{
		{"", 20, 41},
		{"&page=2", 20, 21},
		{"&page=3", 1, 1},
		{"&page=4", 0, 0},
	} {
		rec := doRequest(t, router, http.MethodGet, target+tc.query, "")
		var result struct {
			Items []Movie `json:"items"`
			Count int     `json:"count"`
		}
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil {
			t.Fatalf("%s: %d %s", tc.query, rec.Code, rec.Body)
		}
		if result.Count != 41 || result.Items == nil || len(result.Items) != tc.size {
			t.Fatalf("%s: count=%d, items=%v", tc.query, result.Count, result.Items)
		}
		for i, m := range result.Items {
			if want := tc.first - int64(i); m.ID != want {
				t.Errorf("%s: items[%d].id=%d, ожидалось %d", tc.query, i, m.ID, want)
			}
		}
	}
}
