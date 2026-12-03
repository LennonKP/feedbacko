package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/identity"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func main() {
	ctx := context.Background()
	input, err := accountInputFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	pool, err := postgres.Open(ctx, requiredEnv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	hash, err := identity.HashPassword(input.password)
	if err != nil {
		log.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback(ctx)

	var tenantID, userID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO tenants (name, slug) VALUES ($1, $2)
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id::text`, input.tenantName, input.tenantSlug).Scan(&tenantID); err != nil {
		log.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `
		WITH updated AS (
			UPDATE users SET name = $1, email = $2, password_hash = $3
			WHERE lower(email) = lower($2)
			RETURNING id
		), inserted AS (
			INSERT INTO users (name, email, password_hash)
			SELECT $1, $2, $3 WHERE NOT EXISTS (SELECT 1 FROM updated)
			RETURNING id
		)
		SELECT id::text FROM updated
		UNION ALL
		SELECT id::text FROM inserted`, input.name, input.email, hash).Scan(&userID); err != nil {
		log.Fatal(err)
	}
	// Preserve memberships in other teams when rotating an account password.
	result, err := tx.Exec(ctx, `UPDATE tenants SET owner_id=$1 WHERE id=$2 AND(owner_id IS NULL OR owner_id=$1)`, userID, tenantID)
	if err != nil || result.RowsAffected() != 1 {
		log.Fatal("este time já possui outro dono; use o fluxo de convite")
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO tenant_members (tenant_id, user_id, role) VALUES ($1, $2, 'owner')
		ON CONFLICT (tenant_id, user_id) DO UPDATE SET role = EXCLUDED.role`, tenantID, userID); err != nil {
		log.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	log.Printf("conta %s criada ou atualizada no espaço %s", input.email, input.tenantSlug)
}

type accountInput struct {
	name, email, password, tenantName, tenantSlug string
}

func accountInputFromEnv() (accountInput, error) {
	input := accountInput{
		name:       strings.TrimSpace(os.Getenv("ACCOUNT_NAME")),
		email:      strings.ToLower(strings.TrimSpace(os.Getenv("ACCOUNT_EMAIL"))),
		password:   os.Getenv("ACCOUNT_PASSWORD"),
		tenantName: strings.TrimSpace(os.Getenv("TENANT_NAME")),
		tenantSlug: strings.ToLower(strings.TrimSpace(os.Getenv("TENANT_SLUG"))),
	}
	if input.name == "" || input.email == "" || input.password == "" || input.tenantName == "" || input.tenantSlug == "" {
		return accountInput{}, fmt.Errorf("defina ACCOUNT_NAME, ACCOUNT_EMAIL, ACCOUNT_PASSWORD, TENANT_NAME e TENANT_SLUG")
	}
	if !strings.Contains(input.email, "@") {
		return accountInput{}, fmt.Errorf("ACCOUNT_EMAIL deve ser um e-mail válido")
	}
	if len(input.password) < 12 {
		return accountInput{}, fmt.Errorf("ACCOUNT_PASSWORD deve ter pelo menos 12 caracteres")
	}
	if !slugPattern.MatchString(input.tenantSlug) {
		return accountInput{}, fmt.Errorf("TENANT_SLUG deve conter apenas letras minúsculas, números e hífens")
	}
	return input, nil
}

func requiredEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("defina %s", key)
	}
	return value
}
