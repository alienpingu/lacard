package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateUser inserts an account.
func (s *Store) CreateUser(ctx context.Context, user domain.User) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO users (id, email, display_name, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, user.ID, user.Email, user.DisplayName, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	return writeError(err)
}

// UserByEmail looks an account up case-insensitively.
func (s *Store) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	var user domain.User
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, email, display_name, password_hash, created_at, updated_at
		FROM users
		WHERE lower(email) = lower($1)
	`, email).Scan(
		&user.ID, &user.Email, &user.DisplayName, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, readError(err)
	}
	return user, nil
}

// UserByID looks an account up by identifier.
func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	var user domain.User
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, email, display_name, password_hash, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id).Scan(
		&user.ID, &user.Email, &user.DisplayName, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, readError(err)
	}
	return user, nil
}
