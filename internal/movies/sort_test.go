package movies

import (
	"net/http"
	"testing"
)

func TestRatingSort(t *testing.T) {
	for _, tc := range []struct {
		values []string
		want   string
	}{
		{nil, "rating DESC NULLS LAST, id DESC"},
		{[]string{"desc"}, "rating DESC NULLS LAST, id DESC"},
		{[]string{"asc"}, "rating ASC NULLS LAST, id DESC"},
	} {
		order, err := parseRatingSort(tc.values)
		if err != nil {
			t.Fatal(err)
		}
		got, err := order.orderBy()
		if err != nil || got != tc.want {
			t.Errorf("sort=%v: получено %q, ожидалось %q, ошибка %v", tc.values, got, tc.want, err)
		}
	}
}

func TestListRejectsInvalidSort(t *testing.T) {
	router := newTestRouter()
	for _, query := range []string{"sort=", "sort=year", "sort=asc,desc", "sort=asc&sort=desc", "sort=desc&sort=desc", "sort=asc&sort=bad"} {
		rec := doRequest(t, router, http.MethodGet, "/api/movies?"+query, "")
		if rec.Code != http.StatusBadRequest || fieldErrors(t, rec)["sort"] == "" {
			t.Errorf("%s: %d %s", query, rec.Code, rec.Body)
		}
	}
}
