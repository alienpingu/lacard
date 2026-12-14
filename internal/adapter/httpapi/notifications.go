package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/domain"
)

type notificationDTO struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	Payload   map[string]any `json:"payload"`
	ReadAt    *time.Time     `json:"read_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

func newNotificationDTO(notification domain.Notification) notificationDTO {
	dto := notificationDTO{
		ID:        notification.ID.String(),
		Kind:      notification.Kind,
		Payload:   notification.Payload,
		CreatedAt: notification.CreatedAt.UTC(),
	}
	if notification.ReadAt != nil {
		readAt := notification.ReadAt.UTC()
		dto.ReadAt = &readAt
	}
	return dto
}

type notificationListInput struct {
	Limit  int `query:"limit" minimum:"0" maximum:"100"`
	Offset int `query:"offset" minimum:"0"`
}

type notificationListOutput struct {
	Body struct {
		Items  []notificationDTO `json:"items"`
		Unread int               `json:"unread"`
	}
}

type notificationPathInput struct {
	NotificationID string `path:"notificationID" format:"uuid"`
}

type preferenceDTO struct {
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
}

type preferenceListOutput struct {
	Body struct {
		Items []preferenceDTO `json:"items"`
	}
}

type updatePreferencesInput struct {
	Body struct {
		Items []struct {
			Kind    string `json:"kind"`
			Enabled bool   `json:"enabled"`
		} `json:"items"`
	}
}

func registerNotificationRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "notifications-list",
		Method:      http.MethodGet,
		Path:        "/v1/notifications",
		Summary:     "List notifications",
		Description: "Newest first, scoped to the caller. Includes the unread total.",
		Tags:        []string{"Notifications"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
	}, func(ctx context.Context, in *notificationListInput) (*notificationListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		page, err := deps.Notifications.List(ctx, identity, in.Limit, in.Offset)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &notificationListOutput{}
		out.Body.Items = make([]notificationDTO, 0, len(page.Items))
		for _, notification := range page.Items {
			out.Body.Items = append(out.Body.Items, newNotificationDTO(notification))
		}
		out.Body.Unread = page.Unread
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "notifications-read",
		Method:        http.MethodPost,
		Path:          "/v1/notifications/{notificationID}/read",
		Summary:       "Mark a notification read",
		Tags:          []string{"Notifications"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *notificationPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		id, err := parseUUID(in.NotificationID)
		if err != nil {
			return nil, err
		}
		if err := deps.Notifications.MarkRead(ctx, identity, id); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "notifications-read-all",
		Method:        http.MethodPost,
		Path:          "/v1/notifications/read-all",
		Summary:       "Mark all notifications read",
		Tags:          []string{"Notifications"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden},
	}, func(ctx context.Context, _ *emptyInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		if err := deps.Notifications.MarkAllRead(ctx, identity); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "notifications-preferences-get",
		Method:      http.MethodGet,
		Path:        "/v1/notifications/preferences",
		Summary:     "Get notification preferences",
		Tags:        []string{"Notifications"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
	}, func(ctx context.Context, _ *emptyInput) (*preferenceListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		preferences, err := deps.Notifications.Preferences(ctx, identity)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &preferenceListOutput{}
		out.Body.Items = make([]preferenceDTO, 0, len(preferences))
		for _, preference := range preferences {
			out.Body.Items = append(out.Body.Items, preferenceDTO{
				Kind: preference.Kind, Enabled: preference.Enabled,
			})
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "notifications-preferences-update",
		Method:      http.MethodPut,
		Path:        "/v1/notifications/preferences",
		Summary:     "Update notification preferences",
		Tags:        []string{"Notifications"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updatePreferencesInput) (*preferenceListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		for _, item := range in.Body.Items {
			if err := deps.Notifications.SetPreference(ctx, identity, item.Kind, item.Enabled); err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
		}
		preferences, err := deps.Notifications.Preferences(ctx, identity)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &preferenceListOutput{}
		out.Body.Items = make([]preferenceDTO, 0, len(preferences))
		for _, preference := range preferences {
			out.Body.Items = append(out.Body.Items, preferenceDTO{
				Kind: preference.Kind, Enabled: preference.Enabled,
			})
		}
		return out, nil
	})
}
