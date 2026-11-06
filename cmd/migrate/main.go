package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	databaseURL := env("DATABASE_URL", "postgres://feedbacko:feedbacko@localhost:5432/feedbacko?sslmode=disable")
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := waitForDatabase(ctx, pool); err != nil {
		log.Fatal(err)
	}
	if err := migrate(ctx, pool, env("MIGRATIONS_DIR", "db/migrations")); err != nil {
		log.Fatal(err)
	}
}

func waitForDatabase(ctx context.Context, pool *pgxpool.Pool) error {
	var err error
	for attempt := 0; attempt < 20; attempt++ {
		if err = pool.Ping(ctx); err == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("postgres não ficou disponível: %w", err)
}

func migrate(ctx context.Context, pool *pgxpool.Pool, directory string) error {
	connection, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer connection.Release()
	if _, err := connection.Exec(ctx, `SELECT pg_advisory_lock(732947102)`); err != nil {
		return err
	}
	defer connection.Exec(ctx, `SELECT pg_advisory_unlock(732947102)`)
	if _, err := connection.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	// Volumes from the first prototype predate migration tracking.
	if _, err := connection.Exec(ctx, `INSERT INTO schema_migrations (version) SELECT '00001_inicial.sql' WHERE to_regclass('public.tenants') IS NOT NULL ON CONFLICT DO NOTHING`); err != nil {
		return err
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return fmt.Errorf("ler migrations: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		var applied bool
		if err := connection.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, entry.Name()).Scan(&applied); err != nil {
			return err
		}
		if applied {
			continue
		}
		body, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			return err
		}
		tx, err := connection.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, string(body)); err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, entry.Name())
		}
		if err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("aplicar %s: %w", entry.Name(), err)
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		log.Printf("migration aplicada: %s", entry.Name())
	}
	return nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
