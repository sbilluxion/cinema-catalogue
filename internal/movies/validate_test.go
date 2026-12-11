package movies

import (
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)

func intPtr(v int) *int { return &v }

func validInput() MovieInput {
	return MovieInput{
		Title:   "Матрица",
		Genre:   "фантастика",
		Year:    intPtr(1999),
		Rating:  intPtr(10),
		Status:  StatusWatched,
		Comment: "  Классика  ",
	}
}

func TestValidateAcceptsValidInput(t *testing.T) {
	out, errs := validInput().ValidateUserInput(testNow)
	if len(errs) != 0 {
		t.Fatalf("ожидались без ошибок, получено: %v", errs)
	}
	if out.Comment != "Классика" {
		t.Errorf("комментарий не обрезан: %q", out.Comment)
	}
	if out.Rating != 10 || out.Year != 1999 || out.Status != StatusWatched {
		t.Errorf("неверные данные: %+v", out)
	}
}

func TestValidateRating(t *testing.T) {
	cases := []struct {
		name   string
		rating *int
		wantOK bool
	}{
		{"11 отклоняется", intPtr(11), false},
		{"0 отклоняется", intPtr(0), false},
		{"1 допустима", intPtr(1), true},
		{"10 допустима", intPtr(10), true},
		{"пусто отклоняется", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := validInput()
			in.Rating = tc.rating
			_, errs := in.ValidateUserInput(testNow)
			_, hasErr := errs["rating"]
			if hasErr == tc.wantOK {
				t.Errorf("rating=%v: ошибки %v", tc.rating, errs)
			}
		})
	}
}

func TestValidateTitle(t *testing.T) {
	in := validInput()
	in.Title = "   "
	if _, errs := in.ValidateUserInput(testNow); errs["title"] == "" {
		t.Error("пустое название должно отклоняться")
	}

	in.Title = strings.Repeat("я", MaxTitleLen+1)
	if _, errs := in.ValidateUserInput(testNow); errs["title"] == "" {
		t.Error("название длиннее 200 символов должно отклоняться")
	}

	in.Title = strings.Repeat("я", MaxTitleLen)
	if _, errs := in.ValidateUserInput(testNow); errs["title"] != "" {
		t.Error("название ровно 200 символов должно проходить")
	}
}

func TestValidateYear(t *testing.T) {
	in := validInput()

	in.Year = intPtr(MinYear - 1)
	if _, errs := in.ValidateUserInput(testNow); errs["year"] == "" {
		t.Error("год до 1895 должен отклоняться")
	}

	in.Year = intPtr(2027) // текущий год 2026, для watched нельзя
	if _, errs := in.ValidateUserInput(testNow); errs["year"] == "" {
		t.Error("будущий год для watched должен отклоняться")
	}

	in.Status = StatusPlanned
	in.Year = intPtr(2028) // для planned допустимо до 2028
	if _, errs := in.ValidateUserInput(testNow); errs["year"] != "" {
		t.Errorf("год 2028 для planned должен проходить: %v", errs)
	}

	in.Year = intPtr(2029)
	if _, errs := in.ValidateUserInput(testNow); errs["year"] == "" {
		t.Error("год 2029 для planned должен отклоняться")
	}
}

func TestValidateGenreAndStatus(t *testing.T) {
	in := validInput()
	in.Genre = "неизвестный"
	if _, errs := in.ValidateUserInput(testNow); errs["genre"] == "" {
		t.Error("жанр вне списка должен отклоняться")
	}

	in = validInput()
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
