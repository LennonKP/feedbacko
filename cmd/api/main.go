package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"feedbacko/internal/adapters/objectstore"
	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/application"
	"feedbacko/internal/httpapi"
	"feedbacko/internal/identity"
)

func main() {
	addr := env("ADDR", ":8080")
	secret := env("JWT_SECRET", "troque-esta-chave-em-producao-com-pelo-menos-32-caracteres")
	pool, err := postgres.Open(context.Background(), env("DATABASE_URL", "postgres://feedbacko:feedbacko@localhost:5432/feedbacko?sslmode=disable"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	identityModule := identity.New(secret, postgres.NewIdentityRepository(pool))
	repository := postgres.NewEditorialRepository(pool)
	categoryRepository := postgres.NewCategoryRepository(pool)
	blobs, err := objectstore.NewMinIO(
		env("S3_ENDPOINT", "http://localhost:9000"),
		env("S3_ACCESS_KEY", "feedbacko"),
		env("S3_SECRET_KEY", "feedbacko-local-secret"),
		env("S3_BUCKET", "feedbacko"),
		env("S3_REGION", "us-east-1"),
	)
	if err != nil {
		log.Fatal(err)
	}
	media := application.NewMedia(blobs, identityModule)
	editorial := application.NewEditorial(repository, categoryRepository, media)
	categories := application.NewCategories(categoryRepository)
	app := httpapi.New(
		identityModule,
		editorial,
		categories,
		media,
		env("WEB_ORIGIN", "http://localhost:5173"),
		env("PROXY_SECRET", ""),
	)

	server := &http.Server{
		Addr:              addr,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("API disponível em http://localhost%s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
