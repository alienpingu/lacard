package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateAPIToken inserts a personal access token.
func (s *Store) CreateAPIToken(ctx context.Context, token domain.APIToken) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO api_tokens (id, user_id, name, token_hash, prefix, scopes, expires_at, last_used_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, token.ID, token.UserID, token.Name, token.TokenHash, token.Prefix, token.Scopes,
		token.ExpiresAt, token.LastUsedAt, token.CreatedAt)
	return writeError(err)
}

// APITokenByHash resolves a live token and its user.
func (s *Store) APITokenByHash(ctx context.Context, hash []byte) (domain.APIToken, domain.User, error) {
	var (
		token domain.APIToken
		user  domain.User
	)

	err := s.q(ctx).QueryRow(ctx, `
		SELECT t.id, t.user_id, t.name, t.token_hash, t.prefix, t.scopes, t.expires_at, t.last_used_at, t.created_at,
		       u.id, u.email, u.display_name, COALESCE(u.avatar_url, ''), u.password_hash, u.is_admin, u.disabled_at, u.created_at, u.updated_at
		FROM api_tokens t
		JOIN users u ON u.id = t.user_id
		WHERE t.token_hash = $1 AND (t.expires_at IS NULL OR t.expires_at > now())
	`, hash).Scan(
		&token.ID, &token.UserID, &token.Name, &token.TokenHash, &token.Prefix,
		&token.Scopes, &token.ExpiresAt, &token.LastUsedAt, &token.CreatedAt,
		&user.ID, &user.Email, &user.DisplayName, &user.AvatarURL, &user.PasswordHash, &user.IsAdmin, &user.DisabledAt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return domain.APIToken{}, domain.User{}, readError(err)
	}
	return token, user, nil
}

// ListAPITokens returns token metadata for one user.
func (s *Store) ListAPITokens(ctx context.Context, userID uuid.UUID) ([]domain.APIToken, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, user_id, name, token_hash, prefix, scopes, expires_at, last_used_at, created_at
		FROM api_tokens
		WHERE user_id = $1
		ORDER BY created_at DESC, id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []domain.APIToken
	for rows.Next() {
		var token domain.APIToken
		if err := rows.Scan(
			&token.ID, &token.UserID, &token.Name, &token.TokenHash, &token.Prefix,
			&token.Scopes, &token.ExpiresAt, &token.LastUsedAt, &token.CreatedAt,
		); err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}
	return tokens, rows.Err()
}

// RevokeAPIToken deletes a token owned by userID.
func (s *Store) RevokeAPIToken(ctx context.Context, userID, tokenID uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `
		DELETE FROM api_tokens WHERE id = $1 AND user_id = $2
	`, tokenID, userID)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// TouchAPIToken records last use, at most once every five minutes per token.
func (s *Store) TouchAPIToken(ctx context.Context, tokenID uuid.UUID) error {
	_, err := s.q(ctx).Exec(ctx, `
		UPDATE api_tokens
		SET last_used_at = now()
		WHERE id = $1
		  AND (last_used_at IS NULL OR last_used_at < now() - interval '5 minutes')
	`, tokenID)
	return writeError(err)
}
