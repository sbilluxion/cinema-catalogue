// Tests for movieapi
package movieapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

type expect struct {
	data  MovieData
	isErr bool
}

type testData struct {
	name        string
	key         string
	movieTitle  string
	movieYear   int
	response    string
	statusCode  int
	closeServer bool
	expectation expect
}

func TestMovieSearching(t *testing.T) {
	tests := []testData{
		{
			name:       "default case",
			key:        "api key",
			movieTitle: "Kingsman",
			movieYear:  2015,
			response: `{
					"Title": "Kingsman",
					"Year":"2015",
					"Rated":"N/A",
					"Released":"09 Feb 2015",
					"Runtime":"N/A",
					"Genre":"Short, Comedy",
					"Director":"Baptiste Magontier",
					"Writer":"Marc Jarousseau, Baptiste Magontier, Nathalie Odzierejko, Tarik Seddak",
					"Actors":"Marc Jarousseau, Nathalie Odzierejko, Guy Amram, Martin Darondeau",
					"Plot":"N/A",
					"Language":"French",
					"Country":"France",
					"Awards":"N/A",
					"Poster":"N/A",
					"Ratings":[],
					"Metascore":"N/A",
					"imdbRating":"N/A",
					"imdbVotes":"N/A",
					"imdbID":"tt6292660",
					"Type":"movie",
					"DVD":"N/A",
					"BoxOffice":"N/A",
					"Production":"N/A",
					"Website":"N/A",
					"Response":"True"
				}`,
			statusCode: http.StatusOK,
			expectation: expect{
				data: MovieData{
					Title:    "Kingsman",
					Year:     "2015",
					Poster:   "N/A",
					Response: "True",
					Error:    "",
				},
				isErr: false,
			},
		},
		{
			name:       "invalid movie",
			key:        "api key",
			movieTitle: "афуаамы",
			movieYear:  2026,
			response:   `{"Response":"False","Error":"Movie not found!"}`,
			statusCode: http.StatusOK,
			expectation: expect{
				data:  MovieData{},
				isErr: true,
			},
		},
		{
			name:       "api requests limit",
			key:        "api key",
			movieTitle: "Kingsman",
			movieYear:  2015,
			response:   `{"Response":"False","Error":"Request limit reached!"}`,
			statusCode: http.StatusUnauthorized,
			expectation: expect{
				data:  MovieData{},
				isErr: true,
			},
		},
		{
			name:       "empty response body",
			key:        "api key",
			movieTitle: "Kingsman",
			movieYear:  2015,
			response:   "",
			statusCode: http.StatusOK,
			expectation: expect{
				isErr: true,
			},
		},
		{
			name:        "connection unavailable",
			key:         "api key",
			movieTitle:  "Kingsman",
			movieYear:   2015,
			statusCode:  http.StatusOK,
			closeServer: true,
			expectation: expect{
				isErr: true,
			},
		},
		{
			name:       "empty api key",
			key:        "",
			movieTitle: "Kingsman",
			movieYear:  2015,
			statusCode: http.StatusOK,
			expectation: expect{
				isErr: true,
			},
		},
	}

	for _, data := range tests {
		t.Run(data.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				if r.Method != http.MethodGet ||
					query.Get("t") != data.movieTitle ||
					query.Get("y") != strconv.Itoa(data.movieYear) ||
					query.Get("apikey") != "api key" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}

				w.WriteHeader(data.statusCode)
				fmt.Fprint(w, data.response)
			}))

			if data.closeServer {
				server.Close()
			} else {
				defer server.Close()
			}

			searcher := MovieSearcher{
				link:       server.URL,
				key:        data.key,
				httpClient: server.Client(),
			}

			movie, err := searcher.FindMovie(context.Background(), data.movieTitle, data.movieYear)

			if err != nil && !data.expectation.isErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if err == nil && data.expectation.isErr {
				t.Fatalf("expected error but it was uncaught")
			}

			if movie != data.expectation.data {
				t.Fatalf("wrong resulted fields")
			}
		})
	}
}
