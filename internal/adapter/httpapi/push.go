package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/domain"
)

type pushKeyOutput struct {
	Body struct {
		Enabled   bool   `json:"enabled"`
		PublicKey string `json:"public_key,omitempty"`
	}
}

type subscribePushInput struct {
	Body struct {
		Endpoint string `json:"endpoint" minLength:"1" maxLength:"2000"`
		Keys     struct {
			P256DH string `json:"p256dh" minLength:"1"`
			Auth   string `json:"auth" minLength:"1"`
		} `json:"keys"`
		UserAgent string `json:"user_agent,omitempty" maxLength:"500"`
	}
}

type unsubscribePushInput struct {
	Body struct {
		Endpoint string `json:"endpoint" minLength:"1" maxLength:"2000"`
	}
}

func registerPushRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "push-public-key",
		Method:      http.MethodGet,
		Path:        "/v1/push/public-key",
		Summary:     "Get the VAPID public key",
		Description: "Returns the application server key used to subscribe a browser endpoint.",
		Tags:        []string{"Push"},
		Errors:      []int{http.StatusUnauthorized},
	}, func(ctx context.Context, _ *emptyInput) (*pushKeyOutput, error) {
		if _, err := requireIdentity(ctx); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &pushKeyOutput{}
		if deps.Push != nil {
			out.Body.Enabled = deps.Push.Enabled()
			out.Body.PublicKey = deps.Push.PublicKey()
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "push-subscribe",
		Method:        http.MethodPost,
		Path:          "/v1/push/subscriptions",
		Summary:       "Register a push endpoint",
		Tags:          []string{"Push"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *subscribePushInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		if deps.Push == nil {
			return nil, apiError(ctx, deps.Logger, domain.Invalid("push", "push notifications are not configured on this server"))
		}
		subscription := domain.PushSubscription{
			Endpoint:  in.Body.Endpoint,
			P256DH:    in.Body.Keys.P256DH,
			Auth:      in.Body.Keys.Auth,
			UserAgent: in.Body.UserAgent,
		}
		if err := deps.Push.Subscribe(ctx, identity, subscription); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "push-unsubscribe",
		Method:        http.MethodDelete,
		Path:          "/v1/push/subscriptions",
		Summary:       "Remove a push endpoint",
		Tags:          []string{"Push"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *unsubscribePushInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		if deps.Push == nil {
			return &emptyOutput{}, nil
		}
		if err := deps.Push.Unsubscribe(ctx, identity, in.Body.Endpoint); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}
