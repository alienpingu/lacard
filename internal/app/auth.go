package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	tokenKindSession  = "session"
	tokenKindAPIToken = "token"
	maxTokenName      = 80
	maxTokenDays      = 3650
)

// AuthServiceConfig wires the authentication use cases.
type AuthServiceConfig struct {
	Users             UserRepository
	Sessions          SessionRepository
	Tokens            APITokenRepository
	Tx                TxManager
	Hasher            PasswordHasher
	TokensGen         TokenGenerator
	IDs               IDGenerator
	Clock             Clock
	SessionTTL        time.Duration
	TokenTTL          time.Duration
	AllowRegistration bool
}

// AuthService implements registration, login, sessions, and API tokens.
type AuthService struct {
	users             UserRepository
	sessions          SessionRepository
	tokens            APITokenRepository
	tx                TxManager
	hasher            PasswordHasher
	tokensGen         TokenGenerator
	ids               IDGenerator
	clock             Clock
	sessionTTL        time.Duration
	tokenTTL          time.Duration
	allowRegistration bool
	dummyHash         string
}

// NewAuthService validates dependencies and prepares a timing-equalizing hash.
func NewAuthService(cfg AuthServiceConfig) (*AuthService, error) {
	if cfg.Users == nil || cfg.Sessions == nil || cfg.Tokens == nil || cfg.Tx == nil ||
		cfg.Hasher == nil || cfg.TokensGen == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("auth service: all dependencies are required")
	}
	if cfg.SessionTTL <= 0 || cfg.TokenTTL <= 0 {
		return nil, fmt.Errorf("auth service: session and token TTLs must be positive")
	}

	dummyHash, err := cfg.Hasher.Hash("lacard-dummy-password-" + uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("auth service: prepare dummy hash: %w", err)
	}

	return &AuthService{
		users:             cfg.Users,
		sessions:          cfg.Sessions,
		tokens:            cfg.Tokens,
		tx:                cfg.Tx,
		hasher:            cfg.Hasher,
		tokensGen:         cfg.TokensGen,
		ids:               cfg.IDs,
		clock:             cfg.Clock,
		sessionTTL:        cfg.SessionTTL,
		tokenTTL:          cfg.TokenTTL,
		allowRegistration: cfg.AllowRegistration,
		dummyHash:         dummyHash,
	}, nil
}

// RegisterCommand creates an account.
type RegisterCommand struct {
	Email       string
	Password    string
	DisplayName string
}

// LoginCommand authenticates with a password.
type LoginCommand struct {
	Email    string
	Password string
}

// CreateTokenCommand creates a personal access token.
type CreateTokenCommand struct {
	Name          string
	Scopes        []string
	ExpiresInDays *int
}

// PasswordTokenCommand creates a token from email and password (CLI login).
type PasswordTokenCommand struct {
	Email         string
	Password      string
	Name          string
	ExpiresInDays *int
}

// SessionResult is returned by registration and login.
type SessionResult struct {
	User             domain.User
	SessionToken     string
	SessionExpiresAt time.Time
}

// TokenResult is returned when a personal access token is created.
type TokenResult struct {
	User     domain.User
	RawToken string
	Token    domain.APIToken
}

// Register creates a user and an initial browser session atomically.
func (s *AuthService) Register(ctx context.Context, cmd RegisterCommand) (SessionResult, error) {
	if !s.allowRegistration {
		return SessionResult{}, fmt.Errorf("%w: registration is disabled", domain.ErrForbidden)
	}

	email := domain.NormalizeEmail(cmd.Email)
	if err := domain.ValidateEmail(email); err != nil {
		return SessionResult{}, err
	}
	displayName := domain.NormalizeDisplayName(cmd.DisplayName)
	if err := domain.ValidateDisplayName(displayName); err != nil {
		return SessionResult{}, err
	}
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return SessionResult{}, err
	}

	passwordHash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return SessionResult{}, fmt.Errorf("hash password: %w", err)
	}

	userID, err := s.ids.New()
	if err != nil {
		return SessionResult{}, fmt.Errorf("generate user id: %w", err)
	}

	now := s.clock.Now()
	user := domain.User{
		ID:           userID,
		Email:        email,
		DisplayName:  displayName,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	session, rawSession, err := s.newSession(user.ID, now)
	if err != nil {
		return SessionResult{}, err
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.users.CreateUser(txCtx, user); err != nil {
			return err
		}
		return s.sessions.CreateSession(txCtx, session)
	})
	if err != nil {
		return SessionResult{}, err
	}

	return SessionResult{
		User:             user,
		SessionToken:     rawSession,
		SessionExpiresAt: session.ExpiresAt,
	}, nil
}

// Login verifies credentials and creates a browser session.
func (s *AuthService) Login(ctx context.Context, cmd LoginCommand) (SessionResult, error) {
	user, err := s.verifyCredentials(ctx, cmd.Email, cmd.Password)
	if err != nil {
		return SessionResult{}, err
	}

	now := s.clock.Now()
	session, rawSession, err := s.newSession(user.ID, now)
	if err != nil {
		return SessionResult{}, err
	}
	if err := s.sessions.CreateSession(ctx, session); err != nil {
		return SessionResult{}, err
	}

	// Best-effort housekeeping; a failure must not block login.
	_ = s.sessions.DeleteExpiredSessions(ctx, user.ID)

	return SessionResult{
		User:             user,
		SessionToken:     rawSession,
		SessionExpiresAt: session.ExpiresAt,
	}, nil
}

// Logout deletes a session by ID. It is idempotent.
func (s *AuthService) Logout(ctx context.Context, sessionID uuid.UUID) error {
	if sessionID == uuid.Nil {
		return nil
	}
	return s.sessions.DeleteSession(ctx, sessionID)
}

// Authenticate resolves a raw session or API token into an Identity.
func (s *AuthService) Authenticate(ctx context.Context, raw string) (Identity, error) {
	hash := s.tokensGen.Hash(raw)

	switch s.tokensGen.Kind(raw) {
	case tokenKindSession:
		session, user, err := s.sessions.SessionByTokenHash(ctx, hash)
		if err != nil {
			return Identity{}, authError(err)
		}
		sessionID := session.ID
		return Identity{
			UserID:      user.ID,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			Kind:        domain.AuthKindSession,
			SessionID:   &sessionID,
		}, nil

	case tokenKindAPIToken:
		token, user, err := s.tokens.APITokenByHash(ctx, hash)
		if err != nil {
			return Identity{}, authError(err)
		}
		// Best-effort; throttled in the repository.
		_ = s.tokens.TouchAPIToken(ctx, token.ID)
		return Identity{
			UserID:      user.ID,
			Email:       user.Email,
			DisplayName: user.DisplayName,
			Kind:        domain.AuthKindToken,
			Scopes:      token.Scopes,
		}, nil

	default:
		return Identity{}, domain.ErrUnauthorized
	}
}

// User returns the current account for /auth/me.
func (s *AuthService) User(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return s.users.UserByID(ctx, id)
}

// CreateTokenWithPassword verifies credentials and issues a personal access token.
func (s *AuthService) CreateTokenWithPassword(ctx context.Context, cmd PasswordTokenCommand) (TokenResult, error) {
	user, err := s.verifyCredentials(ctx, cmd.Email, cmd.Password)
	if err != nil {
		return TokenResult{}, err
	}
	return s.createToken(ctx, user, CreateTokenCommand{
		Name:          cmd.Name,
		ExpiresInDays: cmd.ExpiresInDays,
	})
}

// CreateToken issues a personal access token for an authenticated caller.
func (s *AuthService) CreateToken(ctx context.Context, actor Identity, cmd CreateTokenCommand) (TokenResult, error) {
	if !actor.CanWrite() {
		return TokenResult{}, domain.ErrForbidden
	}
	user, err := s.users.UserByID(ctx, actor.UserID)
	if err != nil {
		return TokenResult{}, err
	}
	return s.createToken(ctx, user, cmd)
}

// ListTokens returns the caller's token metadata. Raw tokens are never returned.
func (s *AuthService) ListTokens(ctx context.Context, actor Identity) ([]domain.APIToken, error) {
	return s.tokens.ListAPITokens(ctx, actor.UserID)
}

// RevokeToken deletes one of the caller's tokens.
func (s *AuthService) RevokeToken(ctx context.Context, actor Identity, tokenID uuid.UUID) error {
	if !actor.CanWrite() {
		return domain.ErrForbidden
	}
	return s.tokens.RevokeAPIToken(ctx, actor.UserID, tokenID)
}

func (s *AuthService) newSession(userID uuid.UUID, now time.Time) (domain.Session, string, error) {
	sessionID, err := s.ids.New()
	if err != nil {
		return domain.Session{}, "", fmt.Errorf("generate session id: %w", err)
	}
	raw, hash, err := s.tokensGen.NewSession()
	if err != nil {
		return domain.Session{}, "", err
	}
	return domain.Session{
		ID:        sessionID,
		UserID:    userID,
		TokenHash: hash,
		ExpiresAt: now.Add(s.sessionTTL),
		CreatedAt: now,
	}, raw, nil
}

func (s *AuthService) verifyCredentials(ctx context.Context, rawEmail, password string) (domain.User, error) {
	email := domain.NormalizeEmail(rawEmail)
	user, err := s.users.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Equalize timing with the "user exists" path.
			_ = s.hasher.Verify(s.dummyHash, password)
			return domain.User{}, domain.ErrUnauthorized
		}
		return domain.User{}, err
	}
	if !s.hasher.Verify(user.PasswordHash, password) {
		return domain.User{}, domain.ErrUnauthorized
	}
	return user, nil
}

func (s *AuthService) createToken(ctx context.Context, user domain.User, cmd CreateTokenCommand) (TokenResult, error) {
	name := strings.TrimSpace(cmd.Name)
	if name == "" {
		name = "token"
	}
	if len(name) > maxTokenName {
		return TokenResult{}, domain.Invalid("name", fmt.Sprintf("must be at most %d characters", maxTokenName))
	}

	scopes, err := normalizeScopes(cmd.Scopes)
	if err != nil {
		return TokenResult{}, err
	}

	if cmd.ExpiresInDays != nil && (*cmd.ExpiresInDays < 0 || *cmd.ExpiresInDays > maxTokenDays) {
		return TokenResult{}, domain.Invalid("expires_in_days", fmt.Sprintf("must be between 0 and %d", maxTokenDays))
	}

	tokenID, err := s.ids.New()
	if err != nil {
		return TokenResult{}, fmt.Errorf("generate token id: %w", err)
	}
	raw, hash, prefix, err := s.tokensGen.NewAPIToken()
	if err != nil {
		return TokenResult{}, err
	}

	now := s.clock.Now()
	var expiresAt *time.Time
	switch {
	case cmd.ExpiresInDays == nil:
		expiry := now.Add(s.tokenTTL)
		expiresAt = &expiry
	case *cmd.ExpiresInDays == 0:
		expiresAt = nil
	default:
		expiry := now.Add(time.Duration(*cmd.ExpiresInDays) * 24 * time.Hour)
		expiresAt = &expiry
	}

	token := domain.APIToken{
		ID:        tokenID,
		UserID:    user.ID,
		Name:      name,
		TokenHash: hash,
		Prefix:    prefix,
		Scopes:    scopes,
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}

	if err := s.tokens.CreateAPIToken(ctx, token); err != nil {
		return TokenResult{}, err
	}

	return TokenResult{User: user, RawToken: raw, Token: token}, nil
}

func normalizeScopes(scopes []string) ([]string, error) {
	if len(scopes) == 0 {
		return []string{domain.ScopeRead, domain.ScopeWrite}, nil
	}

	seen := make(map[string]bool, len(scopes))
	for _, scope := range scopes {
		if scope != domain.ScopeRead && scope != domain.ScopeWrite {
			return nil, domain.Invalid("scopes", "must contain only read or write")
		}
		seen[scope] = true
	}

	result := make([]string, 0, len(seen))
	if seen[domain.ScopeRead] {
		result = append(result, domain.ScopeRead)
	}
	if seen[domain.ScopeWrite] {
		result = append(result, domain.ScopeWrite)
	}
	return result, nil
}

func authError(err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrUnauthorized
	}
	return err
}
