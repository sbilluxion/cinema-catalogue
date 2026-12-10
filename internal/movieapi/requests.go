// package movieapi provides interaction with external api
package movieapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var ErrMovieNotFound = errors.New("movie not found")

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
}

func (searcher *MovieSearcher) SetParams(key string, clientTimeout time.Duration) {
	httpClient := &http.Client{
		Timeout: clientTimeout,
	}

	*searcher = MovieSearcher{
		link:       "http://www.omdbapi.com/",
		key:        key,
		httpClient: httpClient,
	}
}

func (searcher MovieSearcher) FindMovie(movieName string) (MovieData, error) {
	params := url.Values{}
	params.Set("apikey", searcher.key)
	params.Set("t", movieName)
	request_link := params.Encode()
	response, err := searcher.httpClient.Get(request_link)

	if err != nil {
		return MovieData{}, fmt.Errorf("cannot get data from api: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return MovieData{}, fmt.Errorf("status code is not 200")
	}

	var data MovieData
	err = json.NewDecoder(response.Body).Decode(&data)

	if err != nil {
		return MovieData{}, fmt.Errorf("cannot parse response: %w", err)
	}

	if data.Response == "False" {
		return MovieData{}, ErrMovieNotFound
	}

	return data, nil
}
