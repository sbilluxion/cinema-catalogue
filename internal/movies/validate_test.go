package movies

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)

func intPtr(v int) *int { return &v }

func validInput() MovieInput {
	return MovieInput{
		Title:   "Матрица",
		Genres:  []string{"фантастика"},
		Year:    intPtr(1999),
		Rating:  intPtr(10),
		Status:  StatusWatched,
		Comment: "  Классика  ",
	}
}

func getFieldErrors(t *testing.T, err error) FieldErrors {
	t.Helper()

	if err == nil {
		return nil
	}

	var fields FieldErrors

	if !errors.As(err, &fields) {
		t.Fatalf("ожидалась ошибка валидации, получено: %v", err)
	}

	return fields
}

func TestValidateAcceptsValidInput(t *testing.T) {
	out, err := validInput().ValidateUserInput(testNow)

	if err != nil {
		t.Fatalf("ожидались без ошибок, получено: %v", err)
	}
	if out.Comment != "Классика" {
		t.Errorf("комментарий не обрезан: %q", out.Comment)
	}
	if out.Rating == nil || *out.Rating != 10 || out.Year != 1999 || out.Status != StatusWatched {
		t.Errorf("неверные данные: %+v", out)
	}
}

func TestValidateRating(t *testing.T) {
	cases := []struct {
		name    string
		rating  *int
		status  string
		want    *int
		wantErr bool
	}{
		{"11 отклоняется", intPtr(11), StatusWatched, nil, true},
		{"0 отклоняется", intPtr(0), StatusWatched, nil, true},
		{"1 допустима", intPtr(1), StatusWatched, intPtr(1), false},
		{"10 допустима", intPtr(10), StatusWatched, intPtr(10), false},
		{"просмотренный без оценки отклоняется", nil, StatusWatched, nil, true},
		{"запланированный без оценки проходит", nil, StatusPlanned, nil, false},
		{"оценка запланированного удаляется", intPtr(7), StatusPlanned, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := validInput()
			in.Rating = tc.rating
			in.Status = tc.status
			out, err := in.ValidateUserInput(testNow)
			errs := getFieldErrors(t, err)
			_, hasErr := errs["rating"]

			if hasErr != tc.wantErr {
				t.Fatalf("ошибки валидации: %v", errs)
			}

			if tc.want == nil && out.Rating != nil {
				t.Errorf("ожидалась пустая оценка, получено %d", *out.Rating)
			}

			if tc.want != nil && (out.Rating == nil || *out.Rating != *tc.want) {
				t.Errorf("ожидалась оценка %d, получено %v", *tc.want, out.Rating)
			}
		})
	}
}

func TestValidateTitle(t *testing.T) {
	in := validInput()
	in.Title = "   "

	if _, err := in.ValidateUserInput(testNow); getFieldErrors(t, err)["title"] == "" { {
		t.Error("пустое название должно отклоняться")
	}

	in.Title = strings.Repeat("я", 201)

	if _, err := in.ValidateUserInput(testNow); getFieldErrors(t, err)["title"] == "" { {
		t.Error("название длиннее 200 символов должно отклоняться")
	}

	in.Title = strings.Repeat("я", 200)

	if _, err := in.ValidateUserInput(testNow); err != nil {
		t.Error("название ровно 200 символов должно проходить")
	}
}

func TestValidateYear(t *testing.T) {
	in := validInput()
	in.Year = intPtr(MinYear - 1)

	if _, err := in.ValidateUserInput(testNow); getFieldErrors(t, err)["year"] == "" {
		t.Error("год до 1895 должен отклоняться")
	}

	in.Year = intPtr(2027) // текущий год 2026, для watched нельзя
	
	if _, err := in.ValidateUserInput(testNow); getFieldErrors(t, err)["year"] == "" {
		t.Error("будущий год для watched должен отклоняться")
	}

	in.Status = StatusPlanned
	in.Year = intPtr(2028) // для planned допустимо до 2028

	if _, err := in.ValidateUserInput(testNow); err != nil {
		t.Errorf("год 2028 для planned должен проходить: %v", errs)
	}

	in.Year = intPtr(2029)

	if _, err := in.ValidateUserInput(testNow); getFieldErrors(t, err)["year"] == "" {
		t.Error("год 2029 для planned должен отклоняться")
	}
}

func TestValidateGenres(t *testing.T) {
	in := validInput()
	in.Genres = []string{"фантастика", "боевик"}
	out, err := in.ValidateUserInput(testNow)
	
	if err != nil || !slices.Equal(out.Genres, in.Genres) {
	    t.Fatalf("жанры: %v, ошибки: %v", out.Genres, err)
	}

	for _, genres := range [][]string{nil, {}, {""}, {"драма", "неизвестный"}, {"драма", "драма"}} {
		in.Genres = genres
		if _, err := in.ValidateUserInput(testNow); getFieldErrors(t, err)["genres"] == "" { {
			t.Errorf("ожидалась ошибка для жанров %q", genres)
		}
	}
}

func TestValidateStatus(t *testing.T) {
	in := validInput()
	in.Status = "maybe"

	if _, errs := in.ValidateUserInput(testNow); errs["status"] == "" {
		t.Error("недопустимый статус должен отклоняться")
	}
}

func TestValidateCommentLength(t *testing.T) {
	in := validInput()
	in.Comment = strings.Repeat("а", MaxCommentLen+1)

	if _, errs := in.ValidateUserInput(testNow); errs["comment"] == "" {
		t.Error("комментарий длиннее 1000 символов должен отклоняться")
	}
}

func TestLikeEscaper(t *testing.T) {
	got := likeEscaper.Replace(`50%_off\`)
	want := `50\%\_off\\`

	if got != want {
		t.Errorf("likeEscaper: получено %q, ожидалось %q", got, want)
	}
}
