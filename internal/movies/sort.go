package movies

import "errors"

type RatingSort string

const (
	RatingDesc RatingSort = "desc"
	RatingAsc  RatingSort = "asc"
)

func parseRatingSort(values []string) (RatingSort, error) {
	if len(values) == 0 {
		return RatingDesc, nil
	}
	if len(values) != 1 {
		return "", errors.New("укажите параметр sort только один раз")
	}
	switch order := RatingSort(values[0]); order {
	case RatingAsc, RatingDesc:
		return order, nil
	default:
		return "", errors.New("допустимые значения: asc, desc")
	}
}

func (s RatingSort) orderBy() (string, error) {
	switch s {
	case RatingAsc:
		return "rating ASC NULLS LAST, id DESC", nil
	case RatingDesc, "":
		return "rating DESC NULLS LAST, id DESC", nil
	default:
		return "", errors.New("неизвестный порядок сортировки")
	}
}
