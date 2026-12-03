package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	mailadapter "feedbacko/internal/adapters/mail"
	"feedbacko/internal/adapters/objectstore"
	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/application"
	"feedbacko/internal/billing"
	"feedbacko/internal/collaboration"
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
	collaborationRepo := postgres.NewCollaborationRepository(pool)
	media.RetainBlob = collaborationRepo.RetainBlob
	collaborationService := collaboration.New(collaborationRepo, secret, env("WEB_ORIGIN", "http://localhost:5173"))
	if smtpAddress := os.Getenv("SMTP_ADDR"); smtpAddress != "" {
		mailer := mailadapter.SMTP{Address: smtpAddress, Username: os.Getenv("SMTP_USER"), Password: os.Getenv("SMTP_PASSWORD"), From: env("SMTP_FROM", "Feedbacko <convites@feedbacko.local>")}
		collaborationService.Mailer = mailer
		go collaborationService.RunMail(context.Background(), mailer, func(err error) { log.Printf("envio de convite pendente: %v", err) })
	} else {
		log.Print("SMTP_ADDR ausente: convites serão enfileirados até configurar o envio")
	}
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

	billingService := &billing.Service{Pool: pool, Provider: &billing.Provider{Token: os.Getenv("MERCADOPAGO_ACCESS_TOKEN")}, WebOrigin: strings.TrimRight(env("WEB_ORIGIN", "http://localhost:5173"), "/"), Secret: os.Getenv("MERCADOPAGO_WEBHOOK_SECRET")}
	if billingService.Enabled() {
		go billingService.Run(context.Background())
	} else {
		log.Print("Mercado Pago não configurado: checkout desabilitado")
	}
	app.WithBilling(billingService).WithAdditionalWebOrigin(os.Getenv("ADDITIONAL_WEB_ORIGIN"))
	server := &http.Server{
		Addr:              addr,
		Handler:           app.WithCollaboration(collaborationService).Routes(),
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
