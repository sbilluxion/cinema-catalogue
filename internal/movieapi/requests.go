// package movieapi provides interaction with external api
package movieapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrMovieNotFound = errors.New("movie not found")
var ErrApiKeyIsMissing = errors.New("api key is missing")

type MovieSearcher struct {
	link       string
	key        string
	httpClient *http.Client
}

type MovieData struct {
	Title    string `json:"Title"`
	Year     string `json:"Year"`
	Poster   string `json:"Poster"`
	Response string `json:"Response"`
	Error    string `json:"Error"`
}

// SetParams create new MovieSearcher object
func (searcher *MovieSearcher) SetParams(key string, clientTimeout time.Duration) {
	httpClient := &http.Client{
		Timeout: clientTimeout,
	}

	*searcher = MovieSearcher{
		link:       "https://www.omdbapi.com/",
		key:        key,
		httpClient: httpClient,
	}
}

// FindMovie searching film in API database. If film wasn't found, return ErrMovieNotFound
func (searcher MovieSearcher) FindMovie(ctx context.Context, movieName string, movieYear int) (MovieData, error) {
	if searcher.key == "" {
		return MovieData{}, ErrApiKeyIsMissing
	}

	params := url.Values{}
	params.Set("apikey", searcher.key)
	params.Set("t", movieName)
	params.Set("y", strconv.Itoa(movieYear))
	requestLink := searcher.link + "?" + params.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestLink, nil)

	if err != nil {
		return MovieData{}, fmt.Errorf("request url building failed")
	}

	response, err := searcher.httpClient.Do(request)

	if err != nil {
		if ctx.Err() != nil {
			return MovieData{}, fmt.Errorf("cannot get data from api: %w", ctx.Err())
		}

		return MovieData{}, fmt.Errorf("cannot get data from api")
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return MovieData{}, fmt.Errorf("status code is not ok: %d", response.StatusCode)
	}

	var data MovieData
	err = json.NewDecoder(response.Body).Decode(&data)

	if err != nil {
		if ctx.Err() != nil {
			return MovieData{}, fmt.Errorf("cannot parse response: %w", ctx.Err())
		}

		return MovieData{}, fmt.Errorf("cannot parse response")
	}

	if data.Response == "False" {
		if data.Error == "Movie not found!" {
			return MovieData{}, ErrMovieNotFound
		}

		return MovieData{}, fmt.Errorf("api error: %s", data.Error)
	}

	isCorrectAnswer := true

	if !strings.EqualFold(movieName, data.Title) || strconv.Itoa(movieYear) != data.Year {
		isCorrectAnswer = false
	}

	if isCorrectAnswer {
		return data, nil
	}

	return MovieData{}, ErrMovieNotFound
}
