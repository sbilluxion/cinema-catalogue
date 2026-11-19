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
	"log"
	"os"
	"time"

	"cinema-catalogue/internal/movies"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("переменная окружения DATABASE_URL не задана")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("создание пула подключений: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("подключение к PostgreSQL: %v", err)
	}

	router := gin.Default()
	api := router.Group("/api")
	movies.NewHandler(movies.NewRepo(pool)).Register(api)

	log.Printf("сервер запущен на :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("сервер остановлен: %v", err)
	}
}
