// Package testsupport provides shared helpers for database-backed tests.
package testsupport

import (
	"context"
	"database/sql"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/alienpingu/lacard/db/migrations"
)

var (
	migrateOnce sync.Once
	migrateErr  error
)

// Postgres returns a clean pool backed by TEST_DATABASE_URL, or skips the test.
// Tests that use it must not run in parallel across packages sharing a database.
func Postgres(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	migrateOnce.Do(func() {
		migrateErr = migrate(dsn)
	})
	if migrateErr != nil {
		t.Fatalf("migrate test database: %v", migrateErr)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		TRUNCATE TABLE card_comments, card_tags, tags, checklist_items, cards, columns,
		               board_members, boards, api_tokens, sessions, users
		RESTART IDENTITY CASCADE
	`); err != nil {
		t.Fatalf("truncate test database: %v", err)
	}

	return pool
}

func migrate(dsn string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(db, ".")
}
