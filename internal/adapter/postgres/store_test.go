package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/adapter/postgres"
	"github.com/alienpingu/lacard/internal/domain"
	"github.com/alienpingu/lacard/internal/testsupport"
)

func newUser(email string) domain.User {
	now := time.Now().UTC()
	return domain.User{
		ID:           uuid.Must(uuid.NewV7()),
		Email:        email,
		DisplayName:  "Test",
		PasswordHash: "$argon2id$placeholder",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func TestTransactionRollback(t *testing.T) {
	pool := testsupport.Postgres(t)
	store := postgres.NewStore(pool)
	ctx := context.Background()

	user := newUser("rollback@example.com")
	err := store.WithinTx(ctx, func(txCtx context.Context) error {
		if err := store.CreateUser(txCtx, user); err != nil {
			return err
		}
		return errors.New("force rollback")
	})
	if err == nil {
		t.Fatal("expected the transaction to fail")
	}

	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 0 {
		t.Fatalf("users after rollback = %d, want 0", count)
	}
}

func TestDuplicateEmailMapsToConflict(t *testing.T) {
	pool := testsupport.Postgres(t)
	store := postgres.NewStore(pool)
	ctx := context.Background()

	first := newUser("duplicate@example.com")
	if err := store.CreateUser(ctx, first); err != nil {
		t.Fatalf("create first user: %v", err)
	}

	second := newUser("DUPLICATE@example.com")
	err := store.CreateUser(ctx, second)
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error = %v, want ErrConflict", err)
	}
	if !strings.Contains(err.Error(), "email") {
		t.Fatalf("error = %v, want an email-specific message", err)
	}
}
