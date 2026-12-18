package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateSession inserts a browser session.
func (s *Store) CreateSession(ctx context.Context, session domain.Session) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at, last_seen_at)
		VALUES ($1, $2, $3, $4, $5, $5)
	`, session.ID, session.UserID, session.TokenHash, session.ExpiresAt, session.CreatedAt)
	return writeError(err)
}

// SessionByTokenHash resolves a live session and its user.
func (s *Store) SessionByTokenHash(ctx context.Context, hash []byte) (domain.Session, domain.User, error) {
	var (
		session domain.Session
		user    domain.User
	)

	err := s.q(ctx).QueryRow(ctx, `
		SELECT s.id, s.user_id, s.token_hash, s.expires_at, s.created_at,
		       u.id, u.email, u.display_name, COALESCE(u.avatar_url, ''), u.password_hash, u.is_admin, u.disabled_at, u.created_at, u.updated_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()
	`, hash).Scan(
		&session.ID, &session.UserID, &session.TokenHash, &session.ExpiresAt, &session.CreatedAt,
		&user.ID, &user.Email, &user.DisplayName, &user.AvatarURL, &user.PasswordHash, &user.IsAdmin, &user.DisabledAt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return domain.Session{}, domain.User{}, readError(err)
	}
	return session, user, nil
}

// DeleteSession removes one session. Missing sessions are not an error.
func (s *Store) DeleteSession(ctx context.Context, id uuid.UUID) error {
	_, err := s.q(ctx).Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	return writeError(err)
}

// DeleteExpiredSessions removes expired sessions for one user.
func (s *Store) DeleteExpiredSessions(ctx context.Context, userID uuid.UUID) error {
	_, err := s.q(ctx).Exec(ctx, `
		DELETE FROM sessions
		WHERE user_id = $1 AND expires_at <= now()
	`, userID)
	return writeError(err)
}

// DeleteUserSessions revokes every browser session for one user.
func (s *Store) DeleteUserSessions(ctx context.Context, userID uuid.UUID) error {
	_, err := s.q(ctx).Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return writeError(err)
}
