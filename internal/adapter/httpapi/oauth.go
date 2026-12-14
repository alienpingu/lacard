package httpapi

import (
	"context"
	"net/http"
	"net/url"

	"github.com/danielgtaylor/huma/v2"
)

type oauthProvidersOutput struct {
	Body struct {
		Items []string `json:"items"`
	}
}

type oauthStartInput struct {
	Provider string `path:"provider" doc:"google or github"`
	Redirect string `query:"redirect" doc:"Relative path to return to after login"`
}

type oauthRedirectOutput struct {
	Location  string        `header:"Location"`
	SetCookie []http.Cookie `header:"Set-Cookie"`
}

type oauthCallbackInput struct {
	Provider string `path:"provider"`
	Code     string `query:"code"`
	State    string `query:"state"`
}

func registerOAuthRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "auth-oauth-providers",
		Method:      http.MethodGet,
		Path:        "/v1/auth/oauth/providers",
		Summary:     "List enabled social providers",
		Tags:        []string{"Auth"},
	}, func(context.Context, *emptyInput) (*oauthProvidersOutput, error) {
		out := &oauthProvidersOutput{}
		out.Body.Items = deps.OAuth.Providers()
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "auth-oauth-start",
		Method:        http.MethodGet,
		Path:          "/v1/auth/oauth/{provider}/start",
		Summary:       "Start social login",
		Description:   "Redirects to the provider authorization page with PKCE and a signed state.",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusFound,
		Errors:        []int{http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *oauthStartInput) (*oauthRedirectOutput, error) {
		location, err := deps.OAuth.Start(in.Provider, in.Redirect)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &oauthRedirectOutput{Location: location}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "auth-oauth-callback",
		Method:        http.MethodGet,
		Path:          "/v1/auth/oauth/{provider}/callback",
		Summary:       "Complete social login",
		Description:   "Validates state and PKCE, links or creates the account, sets the session cookie, and redirects into the app.",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusFound,
		Errors:        []int{http.StatusFound},
	}, func(ctx context.Context, in *oauthCallbackInput) (*oauthRedirectOutput, error) {
		result, err := deps.OAuth.Callback(ctx, in.Provider, in.Code, in.State)
		if err != nil {
			target := "/login?oauth_error=" + url.QueryEscape(oauthErrorMessage(err))
			return &oauthRedirectOutput{Location: target}, nil
		}
		return &oauthRedirectOutput{
			Location:  "/boards",
			SetCookie: []http.Cookie{sessionCookie(result.SessionToken, result.SessionExpiresAt, deps.CookieSecure)},
		}, nil
	})
}

func oauthErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	if len(message) > 300 {
		message = message[:300]
	}
	return message
}
