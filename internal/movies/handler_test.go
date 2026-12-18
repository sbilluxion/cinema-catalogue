package movies

import (
	"cinema-catalogue/internal/movieapi"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// newTestRouter собирает маршруты без БД: тесты проверяют только пути ошибок,
// которые завершаются до обращения к репозиторию.
func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewHandler(NewRepo(nil), &movieapi.MovieSearcher{}).Register(r.Group("/api"))
	return r
}

func doRequest(t *testing.T, r http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func fieldErrors(t *testing.T, rec *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var resp struct {
		Error  string            `json:"error"`
		Fields map[string]string `json:"fields"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("ответ не JSON: %v, тело: %s", err, rec.Body.String())
	}
	if resp.Error != "validation_error" {
		t.Fatalf("ожидалась validation_error, получено %q", resp.Error)
	}
	return resp.Fields
}

func TestPostRequiresConfirmationWhenAPIUnavailable(t *testing.T) {
	request := doRequest(t, newTestRouter(), http.MethodPost, "/api/movies", editBody)

	if request.Code != http.StatusConflict {
		t.Fatalf("статус: %d, ожидался 409, тело: %s", request.Code, request.Body.String())
	}

	var resp struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(request.Body.Bytes(), &resp); err != nil {
		t.Fatalf("ответ не JSON: %v, тело: %s", err, request.Body.String())
	}

	if resp.Error != "api_unavailable" {
		t.Errorf("код: %q, ожидался api_unavailable", resp.Error)
	}
}

func TestPostRejectsFractionalRatingWithFieldMessage(t *testing.T) {
	body := `{"title":"Матрица","genres":["фантастика","боевик"],"year":1999,"rating":7.5,"status":"watched"}`
	rec := doRequest(t, newTestRouter(), http.MethodPost, "/api/movies", body)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус: %d, ожидался 400", rec.Code)
	}
	if fields := fieldErrors(t, rec); fields["rating"] == "" {
		t.Errorf("нет ошибки для поля rating: %v", fields)
	}
}

func TestPostReportsAllInvalidFields(t *testing.T) {
	body := `{"title":"","genres":["драма","нет такого"],"year":1800,"rating":11,"status":"watched"}`
	rec := doRequest(t, newTestRouter(), http.MethodPost, "/api/movies", body)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус: %d, ожидался 400", rec.Code)
	}
	fields := fieldErrors(t, rec)
	for _, name := range []string{"title", "genres", "year", "rating"} {
		if fields[name] == "" {
			t.Errorf("нет ошибки для поля %s: %v", name, fields)
		}
	}
}

func TestCreateAndUpdateRejectLongTitle(t *testing.T) {
	router := newTestRouter()
	body := fmt.Sprintf(`{"title":%q,"genres":["фантастика","боевик"],"year":1999,"rating":7,"status":"watched"}`,
		strings.Repeat("я", 201))

	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/movies"},
		{http.MethodPut, "/api/movies/1"},
	} {
		t.Run(route.method, func(t *testing.T) {
			rec := doRequest(t, router, route.method, route.path, body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус: %d, ожидался 400", rec.Code)
			}
			if got := fieldErrors(t, rec)["title"]; got != "не более 200 символов" {
				t.Errorf("ошибка поля title: %q", got)
			}
		})
	}
}

func TestPostRejectsBrokenJSON(t *testing.T) {
	rec := doRequest(t, newTestRouter(), http.MethodPost, "/api/movies", `{"title":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус: %d, ожидался 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "invalid_json") {
		t.Errorf("ожидался код invalid_json: %s", rec.Body.String())
	}
}

func TestListRejectsBadParams(t *testing.T) {
	cases := map[string]string{
		"неизвестный жанр":  "/api/movies?genre=нет",
		"плохой статус":     "/api/movies?status=maybe",
		"плохая сортировка": "/api/movies?sort=random",
	}
	for name, target := range cases {
		t.Run(name, func(t *testing.T) {
			rec := doRequest(t, newTestRouter(), http.MethodGet, target, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("статус: %d, ожидался 400", rec.Code)
			}
			fieldErrors(t, rec)
		})
	}
}

func TestGetGenres(t *testing.T) {
	t.Run("default case", func(t *testing.T) {
		rec := doRequest(t, newTestRouter(), http.MethodGet, "/api/genres", "")

		if rec.Code != http.StatusOK {
			t.Fatalf("status: %d, expected: %d", rec.Code, http.StatusOK)
		}

		var response struct {
			Items []string `json:"items"`
			Count int      `json:"count"`
		}

		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("cannot parse JSON: %v, body: %s", err, rec.Body.Bytes())
		}

		if !slices.Equal(Genres, response.Items) || response.Count != len(Genres) {
			t.Fatalf(`wrong genres list: "items": %v, "count": %d`, response.Items, response.Count)
		}
	})
}

const editBody = `{"title":" Матрица ","genres":["фантастика","боевик"],"year":1999,"rating":9,"status":"watched","comment":"Отлично"}`

func TestMovieInputHTTP(t *testing.T) {
	r := newTestRouter()
	for _, tc := range []struct{ method, id, body, field string }{
		{"GET", "0", "", "id"}, {"PUT", "abc", editBody, "id"},
		{"PUT", "1", "{}", "title"},
		{"PUT", "1", strings.Replace(editBody, "9,", "7.5,", 1), "year"},
		{"PUT", "1", strings.Replace(editBody, ":9,", ":11,", 1), "rating"},
		{"PUT", "1", strings.Replace(editBody, ":9,", ":7.5,", 1), "rating"},
		{"PUT", "1", editBody + "{}", ""}, {"PUT", "1", "{", ""},
		{"PUT", "1", `{"created_at":"yesterday"}`, ""},
	} {
		rec := doRequest(t, r, tc.method, "/api/movies/"+tc.id, tc.body)
		if rec.Code != 400 {
			t.Fatalf("%s: %d", tc.body, rec.Code)
		}
		if tc.field != "" && fieldErrors(t, rec)[tc.field] == "" {
			t.Errorf("нет ошибки %s: %s", tc.field, rec.Body)
		}
	}
}

func TestGenreFilter(t *testing.T) {
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"genre=", nil},
		{"genre=драма", []string{"драма"}},
		{"genre=драма&genre=боевик", []string{"драма", "боевик"}},
		{"genres=драма,+боевик", []string{"драма", "боевик"}},
		{"genre=драма&genres=драма,боевик", []string{"драма", "боевик"}},
	} {
		query, err := url.ParseQuery(tc.query)
		if err != nil {
			t.Fatal(err)
		}
		fields := FieldErrors{}
		if got := genreFilter(query, fields); !slices.Equal(got, tc.want) || len(fields) != 0 {
			t.Errorf("%s: жанры %v, ошибки %v", tc.query, got, fields)
		}
	}
}

func TestListRejectsInvalidSecondGenre(t *testing.T) {
	router := newTestRouter()
	for key, query := range map[string]string{
		"genre":  "genre=драма&genre=нет",
		"genres": "genres=драма,нет",
	} {
		rec := doRequest(t, router, http.MethodGet, "/api/movies?"+query, "")
		if rec.Code != http.StatusBadRequest || fieldErrors(t, rec)[key] == "" {
			t.Errorf("%s: %d %s", query, rec.Code, rec.Body)
		}
	}
}

func TestCreateAndUpdateRejectInvalidGenres(t *testing.T) {
	router := newTestRouter()
	for method, path := range map[string]string{"POST": "/api/movies", "PUT": "/api/movies/1"} {
		for _, genres := range []string{`null`, `[]`, `"драма"`, `["драма",1]`, `["драма","драма"]`, `["драма","нет"]`} {
			body := strings.Replace(editBody, `["фантастика","боевик"]`, genres, 1)
			rec := doRequest(t, router, method, path, body)
			if rec.Code != http.StatusBadRequest || fieldErrors(t, rec)["genres"] == "" {
				t.Errorf("%s %s: %d %s", method, genres, rec.Code, rec.Body)
			}
		}
		for _, body := range []string{editBody + "{}", strings.Replace(editBody, `"genres"`, `"genre"`, 1)} {
			rec := doRequest(t, router, method, path, body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s %s: %d %s", method, body, rec.Code, rec.Body)
			}
		}
	}
}
