// send-mail drains available invitation messages; schedule this in scale-to-zero environments.
package main

import (
	"context"
	mailadapter "feedbacko/internal/adapters/mail"
	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/collaboration"
	"log"
	"os"
	"time"
)

func main() {
	if os.Getenv("SMTP_ADDR") == "" || os.Getenv("JWT_SECRET") == "" || os.Getenv("SMTP_FROM") == "" {
		log.Fatal("defina SMTP_ADDR, SMTP_FROM e JWT_SECRET")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	pool, err := postgres.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	s := collaboration.New(postgres.NewCollaborationRepository(pool), os.Getenv("JWT_SECRET"), "")
	mailer := mailadapter.SMTP{Address: os.Getenv("SMTP_ADDR"), From: os.Getenv("SMTP_FROM"), Username: os.Getenv("SMTP_USER"), Password: os.Getenv("SMTP_PASSWORD")}
	for i := 0; i < 5; i++ {
		if err = s.DeliverOne(ctx, mailer); err != nil {
			log.Fatal(err)
		}
	}
}
