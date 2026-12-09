package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/oauth2"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	defaultOAuthStateTTL = 10 * time.Minute
	oauthStateIssuer     = "lacard-oauth"
)

// OAuthIdentity is the verified external account returned by a provider.
type OAuthIdentity struct {
	ProviderUserID string
	Email          string
	DisplayName    string
	EmailVerified  bool
}

// OAuthProvider starts and completes one authorization-code flow with PKCE.
type OAuthProvider interface {
	Name() string
	AuthCodeURL(state, verifier string) string
	Exchange(ctx context.Context, code, verifier string) (OAuthIdentity, error)
}

// OAuthServiceConfig wires social login.
type OAuthServiceConfig struct {
	Providers         map[string]OAuthProvider
	Accounts          OAuthAccountRepository
	Users             UserRepository
	Sessions          SessionRepository
	Tx                TxManager
	Hasher            PasswordHasher
	TokensGen         TokenGenerator
	IDs               IDGenerator
	Clock             Clock
	SessionTTL        time.Duration
	StateTTL          time.Duration
	StateSecret       string
	AllowRegistration bool
}

// OAuthService links provider identities to local accounts and creates sessions.
type OAuthService struct {
	providers         map[string]OAuthProvider
	accounts          OAuthAccountRepository
	users             UserRepository
	sessions          SessionRepository
	tx                TxManager
	hasher            PasswordHasher
	tokensGen         TokenGenerator
	ids               IDGenerator
	clock             Clock
	sessionTTL        time.Duration
	stateTTL          time.Duration
	stateSecret       []byte
	allowRegistration bool
}

// NewOAuthService validates dependencies.
func NewOAuthService(cfg OAuthServiceConfig) (*OAuthService, error) {
	if len(cfg.Providers) == 0 {
		return nil, nil
	}
	if cfg.Accounts == nil || cfg.Users == nil || cfg.Sessions == nil || cfg.Tx == nil ||
		cfg.Hasher == nil || cfg.TokensGen == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("oauth service: all dependencies are required")
	}
	if cfg.SessionTTL <= 0 || cfg.StateSecret == "" {
		return nil, fmt.Errorf("oauth service: session TTL and state secret are required")
	}
	stateTTL := cfg.StateTTL
	if stateTTL <= 0 {
		stateTTL = defaultOAuthStateTTL
	}
	return &OAuthService{
		providers:         cfg.Providers,
		accounts:          cfg.Accounts,
		users:             cfg.Users,
		sessions:          cfg.Sessions,
		tx:                cfg.Tx,
		hasher:            cfg.Hasher,
		tokensGen:         cfg.TokensGen,
		ids:               cfg.IDs,
		clock:             cfg.Clock,
		sessionTTL:        cfg.SessionTTL,
		stateTTL:          stateTTL,
		stateSecret:       []byte(cfg.StateSecret),
		allowRegistration: cfg.AllowRegistration,
	}, nil
}

// Providers returns the enabled provider names, sorted.
func (s *OAuthService) Providers() []string {
	names := make([]string, 0, len(s.providers))
	for name := range s.providers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Start builds a provider authorization URL with a signed state and PKCE verifier.
func (s *OAuthService) Start(provider, redirectPath string) (string, error) {
	provider = domain.NormalizeProvider(provider)
	implementation, ok := s.providers[provider]
	if !ok {
		return "", fmt.Errorf("%w: provider is not enabled", domain.ErrNotFound)
	}
	if redirectPath == "" || !strings.HasPrefix(redirectPath, "/") || strings.HasPrefix(redirectPath, "//") {
		redirectPath = "/boards"
	}
	now := s.clock.Now()
	verifier := oauth2.GenerateVerifier()
	claims := jwt.MapClaims{
		"iss":      oauthStateIssuer,
		"provider": provider,
		"verifier": verifier,
		"nonce":    uuid.NewString(),
		"redirect": redirectPath,
		"iat":      now.Unix(),
		"exp":      now.Add(s.stateTTL).Unix(),
	}
	state, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.stateSecret)
	if err != nil {
		return "", fmt.Errorf("sign oauth state: %w", err)
	}
	return implementation.AuthCodeURL(state, verifier), nil
}

// Callback validates state, exchanges the code, links or creates the account,
// and starts a browser session.
func (s *OAuthService) Callback(ctx context.Context, provider, code, state string) (SessionResult, error) {
	redirect, err := s.parseState(state, provider)
	if err != nil {
		return SessionResult{}, err
	}
	_ = redirect
	provider = domain.NormalizeProvider(provider)
	implementation, ok := s.providers[provider]
	if !ok {
		return SessionResult{}, fmt.Errorf("%w: provider is not enabled", domain.ErrNotFound)
	}
	identity, err := implementation.Exchange(ctx, code, s.verifierFromState(state, provider))
	if err != nil {
		return SessionResult{}, err
	}
	if !identity.EmailVerified {
		return SessionResult{}, domain.Invalid("email", "provider did not verify the email address")
	}
	email := domain.NormalizeEmail(identity.Email)
	if err := domain.ValidateEmail(email); err != nil {
		return SessionResult{}, err
	}

	account, err := s.accounts.OAuthAccountByProviderID(ctx, provider, identity.ProviderUserID)
	linked := err == nil
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return SessionResult{}, err
	}

	var user domain.User
	if linked {
		user, err = s.users.UserByID(ctx, account.UserID)
		if err != nil {
			return SessionResult{}, err
		}
	} else {
		user, err = s.users.UserByEmail(ctx, email)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return SessionResult{}, err
		}
		if errors.Is(err, domain.ErrNotFound) {
			if !s.allowRegistration {
				return SessionResult{}, fmt.Errorf("%w: registration is disabled", domain.ErrForbidden)
			}
			user, err = s.newOAuthUser(identity, email)
			if err != nil {
				return SessionResult{}, err
			}
		}
	}

	now := s.clock.Now()
	session, rawSession, err := s.newSession(user.ID, now)
	if err != nil {
		return SessionResult{}, err
	}
	link := domain.OAuthAccount{
		UserID:         user.ID,
		Provider:       provider,
		ProviderUserID: identity.ProviderUserID,
		Email:          email,
		CreatedAt:      now,
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if !linked {
			if existing, err := s.users.UserByEmail(txCtx, email); err != nil {
				if !errors.Is(err, domain.ErrNotFound) {
					return err
				}
				if err := s.users.CreateUser(txCtx, user); err != nil {
					return err
				}
			} else {
				user = existing
			}
			link.UserID = user.ID
			if err := s.accounts.CreateOAuthAccount(txCtx, link); err != nil {
				return err
			}
		}
		return s.sessions.CreateSession(txCtx, session)
	})
	if err != nil {
		return SessionResult{}, err
	}
	return SessionResult{User: user, SessionToken: rawSession, SessionExpiresAt: session.ExpiresAt}, nil
}

func (s *OAuthService) newOAuthUser(identity OAuthIdentity, email string) (domain.User, error) {
	id, err := s.ids.New()
	if err != nil {
		return domain.User{}, fmt.Errorf("generate user id: %w", err)
	}
	name := domain.NormalizeDisplayName(identity.DisplayName)
	if name == "" || len(name) > domain.MaxDisplayNameLength {
		name = email
	}
	if len(name) > domain.MaxDisplayNameLength {
		name = name[:domain.MaxDisplayNameLength]
	}
	// OAuth accounts have no usable password; store a random unreachable hash.
	hash, err := s.hasher.Hash("oauth-" + uuid.NewString())
	if err != nil {
		return domain.User{}, fmt.Errorf("hash oauth placeholder: %w", err)
	}
	now := s.clock.Now()
	return domain.User{
		ID:           id,
		Email:        email,
		DisplayName:  name,
		PasswordHash: hash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (s *OAuthService) newSession(userID uuid.UUID, now time.Time) (domain.Session, string, error) {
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

func (s *OAuthService) parseState(state, provider string) (string, error) {
	claims, err := s.stateClaims(state)
	if err != nil {
		return "", err
	}
	if claims["provider"] != domain.NormalizeProvider(provider) {
		return "", domain.Invalid("state", "does not match the provider")
	}
	redirect, _ := claims["redirect"].(string)
	if redirect == "" || !strings.HasPrefix(redirect, "/") {
		redirect = "/boards"
	}
	return redirect, nil
}

func (s *OAuthService) verifierFromState(state, provider string) string {
	claims, err := s.stateClaims(state)
	if err != nil || claims["provider"] != domain.NormalizeProvider(provider) {
		return ""
	}
	verifier, _ := claims["verifier"].(string)
	return verifier
}

func (s *OAuthService) stateClaims(state string) (jwt.MapClaims, error) {
	parsed, err := jwt.Parse(state, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.stateSecret, nil
	}, jwt.WithIssuer(oauthStateIssuer), jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid {
		return nil, domain.Invalid("state", "is invalid or expired")
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, domain.Invalid("state", "is invalid")
	}
	return claims, nil
}
