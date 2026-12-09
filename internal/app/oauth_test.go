package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
	"github.com/alienpingu/lacard/internal/platform/password"
	"github.com/alienpingu/lacard/internal/platform/token"
)

type fakeProvider struct {
	identity appIdentity
	state    string
	verifier string
}

type appIdentity = OAuthIdentity

func (p *fakeProvider) Name() string { return "fake" }

func (p *fakeProvider) AuthCodeURL(state, verifier string) string {
	p.state = state
	p.verifier = verifier
	return "https://provider.test/authorize?state=" + state
}

func (p *fakeProvider) Exchange(_ context.Context, code, verifier string) (OAuthIdentity, error) {
	if code == "" || verifier == "" || verifier != p.verifier {
		return OAuthIdentity{}, errors.New("bad code or verifier")
	}
	return p.identity, nil
}

type oauthUsers struct {
	UserRepository
	byID    map[uuid.UUID]domain.User
	byEmail map[string]domain.User
	created int
}

func (u *oauthUsers) UserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	user, ok := u.byID[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (u *oauthUsers) UserByEmail(_ context.Context, email string) (domain.User, error) {
	user, ok := u.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (u *oauthUsers) CreateUser(_ context.Context, user domain.User) error {
	u.created++
	if u.byID == nil {
		u.byID = make(map[uuid.UUID]domain.User)
	}
	if u.byEmail == nil {
		u.byEmail = make(map[string]domain.User)
	}
	u.byID[user.ID] = user
	u.byEmail[user.Email] = user
	return nil
}

type oauthAccounts struct {
	OAuthAccountRepository
	byProvider map[string]domain.OAuthAccount
	created    int
}

func (a *oauthAccounts) OAuthAccountByProviderID(_ context.Context, provider, providerUserID string) (domain.OAuthAccount, error) {
	account, ok := a.byProvider[provider+":"+providerUserID]
	if !ok {
		return domain.OAuthAccount{}, domain.ErrNotFound
	}
	return account, nil
}

func (a *oauthAccounts) CreateOAuthAccount(_ context.Context, account domain.OAuthAccount) error {
	a.created++
	if a.byProvider == nil {
		a.byProvider = make(map[string]domain.OAuthAccount)
	}
	a.byProvider[account.Provider+":"+account.ProviderUserID] = account
	return nil
}

type oauthSessions struct {
	SessionRepository
	created int
}

func (s *oauthSessions) CreateSession(context.Context, domain.Session) error {
	s.created++
	return nil
}

type oauthTx struct{}

func (oauthTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type oauthIDs struct{}

func (oauthIDs) New() (uuid.UUID, error) { return uuid.New(), nil }

type oauthClock time.Time

func (c oauthClock) Now() time.Time { return time.Time(c) }

func newOAuthFixture(t *testing.T) (*OAuthService, *fakeProvider, *oauthUsers, *oauthAccounts, *oauthSessions) {
	t.Helper()
	hasher, err := password.New(password.FastParams())
	if err != nil {
		t.Fatalf("hasher: %v", err)
	}
	provider := &fakeProvider{identity: OAuthIdentity{
		ProviderUserID: "provider-1",
		Email:          "Alice@Example.com",
		DisplayName:    "Alice",
		EmailVerified:  true,
	}}
	users := &oauthUsers{}
	accounts := &oauthAccounts{}
	sessions := &oauthSessions{}
	service, err := NewOAuthService(OAuthServiceConfig{
		Providers:         map[string]OAuthProvider{"fake": provider},
		Accounts:          accounts,
		Users:             users,
		Sessions:          sessions,
		Tx:                oauthTx{},
		Hasher:            hasher,
		TokensGen:         token.Generator{},
		IDs:               oauthIDs{},
		Clock:             oauthClock(time.Unix(1_800_000_000, 0)),
		SessionTTL:        time.Hour,
		StateSecret:       "test-state-secret",
		AllowRegistration: true,
	})
	if err != nil {
		t.Fatalf("new oauth service: %v", err)
	}
	return service, provider, users, accounts, sessions
}

func startOAuth(t *testing.T, service *OAuthService, provider *fakeProvider) {
	t.Helper()
	if _, err := service.Start("fake", "/boards"); err != nil {
		t.Fatalf("start: %v", err)
	}
	if provider.state == "" || provider.verifier == "" {
		t.Fatal("state or verifier missing")
	}
}

func TestOAuthLinksExistingEmailAccount(t *testing.T) {
	service, provider, users, accounts, sessions := newOAuthFixture(t)
	existing := domain.User{ID: uuid.New(), Email: "alice@example.com", DisplayName: "Alice"}
	users.byID = map[uuid.UUID]domain.User{existing.ID: existing}
	users.byEmail = map[string]domain.User{existing.Email: existing}

	startOAuth(t, service, provider)
	result, err := service.Callback(context.Background(), "fake", "code", provider.state)
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	if users.created != 0 {
		t.Fatalf("created %d users, want 0", users.created)
	}
	if accounts.created != 1 || sessions.created != 1 {
		t.Fatalf("accounts=%d sessions=%d", accounts.created, sessions.created)
	}
	if result.User.ID != existing.ID || result.SessionToken == "" {
		t.Fatalf("result = %#v", result)
	}
}

func TestOAuthCreatesNewAccountWhenAllowed(t *testing.T) {
	service, provider, users, accounts, _ := newOAuthFixture(t)
	startOAuth(t, service, provider)
	result, err := service.Callback(context.Background(), "fake", "code", provider.state)
	if err != nil {
		t.Fatalf("callback: %v", err)
	}
	if users.created != 1 || accounts.created != 1 {
		t.Fatalf("users=%d accounts=%d", users.created, accounts.created)
	}
	if result.User.Email != "alice@example.com" {
		t.Fatalf("email = %q", result.User.Email)
	}
}

func TestOAuthRegistrationDisabled(t *testing.T) {
	service, provider, _, _, _ := newOAuthFixture(t)
	service.allowRegistration = false
	startOAuth(t, service, provider)
	if _, err := service.Callback(context.Background(), "fake", "code", provider.state); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("error = %v, want forbidden", err)
	}
}

func TestOAuthRejectsUnverifiedEmailAndBadState(t *testing.T) {
	service, provider, _, _, _ := newOAuthFixture(t)
	provider.identity.EmailVerified = false
	startOAuth(t, service, provider)
	if _, err := service.Callback(context.Background(), "fake", "code", provider.state); err == nil {
		t.Fatal("unverified email accepted")
	}
	provider.identity.EmailVerified = true
	if _, err := service.Callback(context.Background(), "fake", "code", "not-a-jwt"); err == nil {
		t.Fatal("bad state accepted")
	}
}
