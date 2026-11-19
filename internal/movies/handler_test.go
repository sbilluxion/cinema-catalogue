package movies

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// newTestRouter собирает маршруты без БД: тесты проверяют только пути ошибок,
// которые завершаются до обращения к репозиторию.
func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewHandler(NewRepo(nil)).Register(r.Group("/api"))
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

func TestPostRejectsFractionalRatingWithFieldMessage(t *testing.T) {
	body := `{"title":"Матрица","genre":"фантастика","year":1999,"rating":7.5,"status":"watched"}`
	rec := doRequest(t, newTestRouter(), http.MethodPost, "/api/movies", body)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус: %d, ожидался 400", rec.Code)
	}
	if fields := fieldErrors(t, rec); fields["rating"] == "" {
		t.Errorf("нет ошибки для поля rating: %v", fields)
	}
}

func TestPostReportsAllInvalidFields(t *testing.T) {
	body := `{"title":"","genre":"нет такого","year":1800,"rating":11,"status":"watched"}`
	rec := doRequest(t, newTestRouter(), http.MethodPost, "/api/movies", body)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус: %d, ожидался 400", rec.Code)
	}
	fields := fieldErrors(t, rec)
	for _, name := range []string{"title", "genre", "year", "rating"} {
		if fields[name] == "" {
			t.Errorf("нет ошибки для поля %s: %v", name, fields)
		}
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
