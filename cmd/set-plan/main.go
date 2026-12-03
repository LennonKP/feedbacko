// set-plan grants administrative access without charging or cancelling a provider subscription.
package main

import (
	"context"
	"feedbacko/internal/adapters/postgres"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ACCOUNT_EMAIL")))
	plan := os.Getenv("PLAN_CODE")
	if email == "" || (plan != "individual" && plan != "studio" && plan != "none") {
		log.Fatal("defina ACCOUNT_EMAIL e PLAN_CODE (individual, studio ou none)")
	}
	var end any
	if raw := os.Getenv("PLAN_ENDS_AT"); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil || !t.After(time.Now()) {
			log.Fatal("PLAN_ENDS_AT deve ser uma data futura RFC3339")
		}
		end = t
	}
	ctx := context.Background()
	pool, err := postgres.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	var user string
	if err = pool.QueryRow(ctx, `SELECT id::text FROM users WHERE lower(email)=$1`, email).Scan(&user); err != nil {
		log.Fatal("conta não encontrada")
	}
	if plan == "none" {
		_, err = pool.Exec(ctx, `DELETE FROM subscriptions WHERE user_id=$1`, user)
	} else {
		_, err = pool.Exec(ctx, `INSERT INTO subscriptions(user_id,plan_code,ends_at) VALUES($1,$2,$3) ON CONFLICT(user_id) DO UPDATE SET plan_code=EXCLUDED.plan_code,starts_at=now(),ends_at=EXCLUDED.ends_at,billing_id=NULL`, user, plan, end)
	}
	if err != nil {
		log.Fatal(err)
	}
	log.Print("direitos de plano atualizados; nenhuma cobrança foi efetuada")
}
