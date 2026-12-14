package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
)

type subscriptionTokenInput struct {
	Body struct {
		Channel string `json:"channel" minLength:"1" maxLength:"200" doc:"board:<uuid> or user:<uuid>"`
	}
}

type realtimeTokenOutput struct {
	Body struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
}

func registerRealtimeRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "realtime-connection-token",
		Method:      http.MethodPost,
		Path:        "/v1/realtime/connection-token",
		Summary:     "Issue a Centrifugo connection token",
		Description: "Short-lived JWT used to authenticate the browser WebSocket connection.",
		Tags:        []string{"Realtime"},
		Errors:      []int{http.StatusUnauthorized},
	}, func(ctx context.Context, _ *emptyInput) (*realtimeTokenOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		token, err := deps.Realtime.ConnectionToken(ctx, identity)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return newRealtimeTokenOutput(token), nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "realtime-subscription-token",
		Method:      http.MethodPost,
		Path:        "/v1/realtime/subscription-token",
		Summary:     "Issue a Centrifugo subscription token",
		Description: "Authorizes one board or personal channel after a membership check.",
		Tags:        []string{"Realtime"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *subscriptionTokenInput) (*realtimeTokenOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		token, err := deps.Realtime.SubscriptionToken(ctx, identity, in.Body.Channel)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return newRealtimeTokenOutput(token), nil
	})
}

func newRealtimeTokenOutput(token app.RealtimeToken) *realtimeTokenOutput {
	out := &realtimeTokenOutput{}
	out.Body.Token = token.Token
	out.Body.ExpiresAt = token.ExpiresAt.UTC()
	return out
}
