package postgres

import (
	"context"

	"github.com/alienpingu/lacard/internal/domain"
)

// OAuthAccountByProviderID loads a linked external identity.
func (s *Store) OAuthAccountByProviderID(ctx context.Context, provider, providerUserID string) (domain.OAuthAccount, error) {
	var account domain.OAuthAccount
	err := s.q(ctx).QueryRow(ctx, `
		SELECT user_id, provider, provider_user_id, email, created_at
		FROM oauth_accounts
		WHERE provider = $1 AND provider_user_id = $2
	`, provider, providerUserID).Scan(&account.UserID, &account.Provider,
		&account.ProviderUserID, &account.Email, &account.CreatedAt)
	if err != nil {
		return domain.OAuthAccount{}, readError(err)
	}
	return account, nil
}

// CreateOAuthAccount inserts a linked external identity.
func (s *Store) CreateOAuthAccount(ctx context.Context, account domain.OAuthAccount) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO oauth_accounts (user_id, provider, provider_user_id, email, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, account.UserID, account.Provider, account.ProviderUserID, account.Email, account.CreatedAt)
	return writeError(err)
}
