package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/app"
)

const sessionDescription = "HttpOnly session cookie used by the browser. CLI and MCP clients use a bearer personal access token instead."

type registerInput struct {
	Body struct {
		Email       string `json:"email" format:"email" maxLength:"320" doc:"Account email"`
		Password    string `json:"password" minLength:"12" maxLength:"200" doc:"At least 12 characters"`
		DisplayName string `json:"display_name" minLength:"1" maxLength:"80" doc:"Name shown to collaborators"`
	}
}

type sessionOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie"`
	Body      struct {
		User userDTO `json:"user"`
	}
}

type loginInput struct {
	Body struct {
		Email    string `json:"email" format:"email"`
		Password string `json:"password"`
	}
}

type meOutput struct {
	Body struct {
		User userDTO `json:"user"`
		Auth struct {
			Kind   string   `json:"kind" enum:"session,token"`
			Scopes []string `json:"scopes,omitempty"`
		} `json:"auth"`
	}
}

type passwordTokenInput struct {
	Body struct {
		Email         string `json:"email" format:"email"`
		Password      string `json:"password"`
		Name          string `json:"name,omitempty" maxLength:"80" doc:"Label for the token, e.g. laptop"`
		ExpiresInDays *int   `json:"expires_in_days,omitempty" minimum:"0" maximum:"3650" doc:"0 means no expiry; omitted uses the server default"`
	}
}

type createTokenInput struct {
	Body struct {
		Name          string   `json:"name,omitempty" maxLength:"80"`
		Scopes        []string `json:"scopes,omitempty" doc:"read, write, or both; defaults to both"`
		ExpiresInDays *int     `json:"expires_in_days,omitempty" minimum:"0" maximum:"3650"`
	}
}

type tokenOutput struct {
	Body struct {
		Token     string   `json:"token" doc:"Shown once; store it securely"`
		TokenInfo tokenDTO `json:"token_info"`
		User      userDTO  `json:"user"`
	}
}

type tokensOutput struct {
	Body struct {
		Items []tokenDTO `json:"items"`
	}
}

type tokenPathInput struct {
	TokenID string `path:"tokenID" format:"uuid"`
}

type emptyInput struct{}

type emptyOutput struct{}

type logoutOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie"`
}

func registerAuthRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "auth-register",
		Method:        http.MethodPost,
		Path:          "/v1/auth/register",
		Summary:       "Create an account",
		Description:   "Creates a user and starts a browser session. " + sessionDescription,
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusCreated,
		Errors: []int{
			http.StatusForbidden,
			http.StatusConflict,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
		},
	}, func(ctx context.Context, in *registerInput) (*sessionOutput, error) {
		result, err := deps.Auth.Register(ctx, app.RegisterCommand{
			Email:       in.Body.Email,
			Password:    in.Body.Password,
			DisplayName: in.Body.DisplayName,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		out := &sessionOutput{
			SetCookie: []http.Cookie{sessionCookie(result.SessionToken, result.SessionExpiresAt, deps.CookieSecure)},
		}
		out.Body.User = newUserDTO(result.User)
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-login",
		Method:      http.MethodPost,
		Path:        "/v1/auth/login",
		Summary:     "Sign in",
		Description: "Verifies a password and starts a browser session.",
		Tags:        []string{"Auth"},
		Errors:      []int{http.StatusUnauthorized, http.StatusUnprocessableEntity, http.StatusTooManyRequests},
	}, func(ctx context.Context, in *loginInput) (*sessionOutput, error) {
		result, err := deps.Auth.Login(ctx, app.LoginCommand{
			Email:    in.Body.Email,
			Password: in.Body.Password,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		out := &sessionOutput{
			SetCookie: []http.Cookie{sessionCookie(result.SessionToken, result.SessionExpiresAt, deps.CookieSecure)},
		}
		out.Body.User = newUserDTO(result.User)
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "auth-logout",
		Method:        http.MethodPost,
		Path:          "/v1/auth/logout",
		Summary:       "Sign out",
		Description:   "Deletes the current session and clears the cookie. Idempotent.",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, _ *emptyInput) (*logoutOutput, error) {
		if identity, ok := identityFrom(ctx); ok && identity.SessionID != nil {
			if err := deps.Auth.Logout(ctx, *identity.SessionID); err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
		}
		return &logoutOutput{
			SetCookie: []http.Cookie{expiredSessionCookie(deps.CookieSecure)},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-me",
		Method:      http.MethodGet,
		Path:        "/v1/auth/me",
		Summary:     "Current user",
		// The handler returns the caller's account and credentials.
		Tags:   []string{"Auth"},
		Errors: []int{http.StatusUnauthorized},
	}, func(ctx context.Context, _ *emptyInput) (*meOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		user, err := deps.Auth.User(ctx, identity.UserID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		out := &meOutput{}
		out.Body.User = newUserDTO(user)
		out.Body.Auth.Kind = string(identity.Kind)
		out.Body.Auth.Scopes = identity.Scopes
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "auth-create-token-with-password",
		Method:        http.MethodPost,
		Path:          "/v1/auth/token",
		Summary:       "Create a personal access token with a password",
		Description:   "CLI login: verifies email and password and returns a bearer token. The token is shown once.",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusCreated,
		Errors: []int{
			http.StatusUnauthorized,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
		},
	}, func(ctx context.Context, in *passwordTokenInput) (*tokenOutput, error) {
		result, err := deps.Auth.CreateTokenWithPassword(ctx, app.PasswordTokenCommand{
			Email:         in.Body.Email,
			Password:      in.Body.Password,
			Name:          in.Body.Name,
			ExpiresInDays: in.Body.ExpiresInDays,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return tokenOutputFrom(result), nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "auth-create-token",
		Method:        http.MethodPost,
		Path:          "/v1/auth/tokens",
		Summary:       "Create a personal access token",
		Description:   "Creates a token for the authenticated user. The raw token is shown once.",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createTokenInput) (*tokenOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		result, err := deps.Auth.CreateToken(ctx, identity, app.CreateTokenCommand{
			Name:          in.Body.Name,
			Scopes:        in.Body.Scopes,
			ExpiresInDays: in.Body.ExpiresInDays,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return tokenOutputFrom(result), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "auth-list-tokens",
		Method:      http.MethodGet,
		Path:        "/v1/auth/tokens",
		Summary:     "List personal access tokens",
		Tags:        []string{"Auth"},
		Errors:      []int{http.StatusUnauthorized},
	}, func(ctx context.Context, _ *emptyInput) (*tokensOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		tokens, err := deps.Auth.ListTokens(ctx, identity)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		items := make([]tokenDTO, 0, len(tokens))
		for _, token := range tokens {
			items = append(items, newTokenDTO(token))
		}
		out := &tokensOutput{}
		out.Body.Items = items
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "auth-revoke-token",
		Method:        http.MethodDelete,
		Path:          "/v1/auth/tokens/{tokenID}",
		Summary:       "Revoke a personal access token",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *tokenPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		tokenID, err := parseUUID(in.TokenID)
		if err != nil {
			return nil, err
		}
		if err := deps.Auth.RevokeToken(ctx, identity, tokenID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

func tokenOutputFrom(result app.TokenResult) *tokenOutput {
	out := &tokenOutput{}
	out.Body.Token = result.RawToken
	out.Body.TokenInfo = newTokenDTO(result.Token)
	out.Body.User = newUserDTO(result.User)
	return out
}

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, huma.Error422UnprocessableEntity("path parameter must be a valid UUID")
	}
	return id, nil
}
