package movies

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestMovieGenresJSON(t *testing.T) {
	movie := Movie{Genres: []string{"фантастика", "боевик"}}
	data, err := json.Marshal(movie)
	if err != nil {
		t.Fatal(err)
	}

	var response struct {
		Genres []string `json:"genres"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(response.Genres, movie.Genres) {
		t.Fatalf("получены жанры %q, ожидались %q", response.Genres, movie.Genres)
	}
}
