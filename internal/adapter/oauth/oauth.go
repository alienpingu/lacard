// Package oauth implements the small provider surface used by social login.
package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/oauth2"

	"github.com/alienpingu/lacard/internal/app"
)

// Identity is the verified external account returned by a provider.
type Identity = app.OAuthIdentity

// Provider starts and completes one OAuth authorization-code flow with PKCE.
type Provider interface {
	Name() string
	AuthCodeURL(state, verifier string) string
	Exchange(ctx context.Context, code, verifier string) (Identity, error)
}

// Google implements Google OpenID Connect.
type Google struct {
	config *oauth2.Config
}

// NewGoogle builds the Google provider with an explicit redirect URL.
func NewGoogle(clientID, clientSecret, redirectURL string) *Google {
	return &Google{config: &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
	}}
}

// Name returns the provider key.
func (g *Google) Name() string { return "google" }

// AuthCodeURL starts the flow with an S256 PKCE challenge.
func (g *Google) AuthCodeURL(state, verifier string) string {
	return g.config.AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.S256ChallengeOption(verifier))
}

// Exchange turns the callback code into a verified Google identity.
func (g *Google) Exchange(ctx context.Context, code, verifier string) (Identity, error) {
	token, err := g.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		var retrieve *oauth2.RetrieveError
		if errors.As(err, &retrieve) {
			return Identity{}, fmt.Errorf("google token exchange: %s %s", retrieve.ErrorCode, retrieve.ErrorDescription)
		}
		return Identity{}, fmt.Errorf("google token exchange: %w", err)
	}
	client := g.config.Client(ctx, token)
	response, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")
	if err != nil {
		return Identity{}, fmt.Errorf("google userinfo: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return Identity{}, fmt.Errorf("google userinfo: status %d", response.StatusCode)
	}
	var profile struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := json.NewDecoder(response.Body).Decode(&profile); err != nil {
		return Identity{}, fmt.Errorf("decode google userinfo: %w", err)
	}
	name := strings.TrimSpace(profile.Name)
	if name == "" {
		name = profile.Email
	}
	return Identity{
		ProviderUserID: profile.Sub,
		Email:          profile.Email,
		DisplayName:    name,
		EmailVerified:  profile.EmailVerified,
	}, nil
}

// GitHub implements GitHub OAuth with the user:email scope.
type GitHub struct {
	config *oauth2.Config
}

// NewGitHub builds the GitHub provider with an explicit redirect URL.
func NewGitHub(clientID, clientSecret, redirectURL string) *GitHub {
	return &GitHub{config: &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"read:user", "user:email"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://github.com/login/oauth/authorize",
			TokenURL: "https://github.com/login/oauth/access_token",
		},
	}}
}

// Name returns the provider key.
func (h *GitHub) Name() string { return "github" }

// AuthCodeURL starts the flow with an S256 PKCE challenge.
func (h *GitHub) AuthCodeURL(state, verifier string) string {
	return h.config.AuthCodeURL(state, oauth2.AccessTypeOnline, oauth2.S256ChallengeOption(verifier))
}

// Exchange turns the callback code into a verified GitHub identity.
func (h *GitHub) Exchange(ctx context.Context, code, verifier string) (Identity, error) {
	token, err := h.config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		var retrieve *oauth2.RetrieveError
		if errors.As(err, &retrieve) {
			return Identity{}, fmt.Errorf("github token exchange: %s %s", retrieve.ErrorCode, retrieve.ErrorDescription)
		}
		return Identity{}, fmt.Errorf("github token exchange: %w", err)
	}
	client := h.config.Client(ctx, token)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return Identity{}, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := client.Do(request)
	if err != nil {
		return Identity{}, fmt.Errorf("github user: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return Identity{}, fmt.Errorf("github user: status %d", response.StatusCode)
	}
	var profile struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(response.Body).Decode(&profile); err != nil {
		return Identity{}, fmt.Errorf("decode github user: %w", err)
	}

	email, verified, err := h.primaryEmail(ctx, client)
	if err != nil {
		return Identity{}, err
	}
	name := strings.TrimSpace(profile.Name)
	if name == "" {
		name = profile.Login
	}
	return Identity{
		ProviderUserID: strconv.FormatInt(profile.ID, 10),
		Email:          email,
		DisplayName:    name,
		EmailVerified:  verified,
	}, nil
}

func (h *GitHub) primaryEmail(ctx context.Context, client *http.Client) (string, bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", false, err
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := client.Do(request)
	if err != nil {
		return "", false, fmt.Errorf("github emails: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("github emails: status %d", response.StatusCode)
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.NewDecoder(response.Body).Decode(&emails); err != nil {
		return "", false, fmt.Errorf("decode github emails: %w", err)
	}
	for _, email := range emails {
		if email.Primary && email.Verified {
			return email.Email, true, nil
		}
	}
	for _, email := range emails {
		if email.Verified {
			return email.Email, true, nil
		}
	}
	return "", false, nil
}
