// Command server — HTTP-сервер каталога фильмов (Gin + PostgreSQL).
//
// Переменные окружения:
//
//	DATABASE_URL — строка подключения к PostgreSQL (обязательна), например
//	               postgres://user:pass@localhost:5432/cinema?sslmode=disable
//	PORT         — порт HTTP-сервера (по умолчанию 8080)
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"cinema-catalogue/internal/config"
	"cinema-catalogue/internal/movieapi"
	"cinema-catalogue/internal/movies"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("something gone wrong while reading .env: %v", err)
	}

	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("cannot load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.DBConnectTimeout)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("создание пула подключений: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("подключение к PostgreSQL: %v", err)
	}

	var searcher movieapi.MovieSearcher
	searcher.SetParams(cfg.APIKey, cfg.APIConnectTimeout)

	router := gin.Default()
	api := router.Group("/api")
	service := movies.NewService(movies.NewRepo(pool), searcher)
	handler := movies.NewHandler(service)
	handler.Register(api)

	router.Static("/assets", "./dist/assets")
	router.StaticFile("/", "./dist/index.html")
	router.NoRoute(func(ctx *gin.Context) {
		if strings.HasPrefix(ctx.Request.URL.Path, "/api/") || ctx.Request.URL.Path == "/api" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error":   "not_found",
				"message": "страница не найдена",
			})

			return
		}

		ctx.File("./dist/index.html")
	})

	log.Printf("сервер запущен на :%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("сервер остановлен: %v", err)
	}
}
