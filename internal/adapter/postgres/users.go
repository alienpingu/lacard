package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateUser inserts an account.
func (s *Store) CreateUser(ctx context.Context, user domain.User) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO users (id, email, display_name, avatar_url, password_hash, is_admin, disabled_at, created_at, updated_at)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9)
	`, user.ID, user.Email, user.DisplayName, user.AvatarURL, user.PasswordHash, user.IsAdmin, user.DisabledAt, user.CreatedAt, user.UpdatedAt)
	return writeError(err)
}

// UserByEmail looks an account up case-insensitively.
func (s *Store) UserByEmail(ctx context.Context, email string) (domain.User, error) {
	return s.scanUser(ctx, `
		SELECT id, email, display_name, COALESCE(avatar_url, ''), password_hash, is_admin, disabled_at, created_at, updated_at
		FROM users
		WHERE lower(email) = lower($1)
	`, email)
}

// UserByID looks an account up by identifier.
func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return s.scanUser(ctx, `
		SELECT id, email, display_name, COALESCE(avatar_url, ''), password_hash, is_admin, disabled_at, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id)
}

// UpdateUser persists profile, admin flag, disabled state, and password.
func (s *Store) UpdateUser(ctx context.Context, user domain.User) (domain.User, error) {
	return s.scanUser(ctx, `
		UPDATE users
		SET email = $2, display_name = $3, avatar_url = NULLIF($4, ''), password_hash = $5, is_admin = $6,
		    disabled_at = $7, updated_at = $8
		WHERE id = $1
		RETURNING id, email, display_name, COALESCE(avatar_url, ''), password_hash, is_admin, disabled_at, created_at, updated_at
	`, user.ID, user.Email, user.DisplayName, user.AvatarURL, user.PasswordHash, user.IsAdmin, user.DisabledAt, user.UpdatedAt)
}

// ListUsers returns accounts matching an optional email/name query.
func (s *Store) ListUsers(ctx context.Context, query string, limit int) ([]domain.User, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	pattern := "%" + strings.TrimSpace(query) + "%"
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, email, display_name, COALESCE(avatar_url, ''), password_hash, is_admin, disabled_at, created_at, updated_at
		FROM users
		WHERE $1 = '' OR email ILIKE $2 OR display_name ILIKE $2
		ORDER BY display_name, email, id
		LIMIT $3
	`, strings.TrimSpace(query), pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(
			&user.ID, &user.Email, &user.DisplayName, &user.AvatarURL, &user.PasswordHash,
			&user.IsAdmin, &user.DisabledAt, &user.CreatedAt, &user.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// CountAdmins counts active admin accounts.
func (s *Store) CountAdmins(ctx context.Context) (int, error) {
	var count int
	err := s.q(ctx).QueryRow(ctx, `
		SELECT count(*) FROM users WHERE is_admin = true AND disabled_at IS NULL
	`).Scan(&count)
	return count, err
}

func (s *Store) scanUser(ctx context.Context, sql string, args ...any) (domain.User, error) {
	var user domain.User
	err := s.q(ctx).QueryRow(ctx, sql, args...).Scan(
		&user.ID, &user.Email, &user.DisplayName, &user.AvatarURL, &user.PasswordHash,
		&user.IsAdmin, &user.DisabledAt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, readError(err)
	}
	return user, nil
}
