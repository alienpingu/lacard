package httpapi

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/domain"
)

// apiError maps domain errors to HTTP problem responses. Unknown errors are
// logged and replaced with a generic 500 so implementation details never leak.
func apiError(log *slog.Logger, err error) error {
	var validation *domain.ValidationError

	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		return huma.Error401Unauthorized("authentication required")

	case errors.Is(err, domain.ErrForbidden):
		return huma.Error403Forbidden(detail(err, "permission denied"))

	case errors.Is(err, domain.ErrNotFound):
		return huma.Error404NotFound(detail(err, "not found"))

	case errors.Is(err, domain.ErrConflict):
		return huma.Error409Conflict(detail(err, "conflict"))

	case errors.As(err, &validation):
		return huma.Error422UnprocessableEntity(validation.Error())

	default:
		if log != nil {
			log.Error("request failed", "error", err)
		}
		return huma.Error500InternalServerError("internal server error")
	}
}

// detail strips the sentinel prefix from a wrapped domain error.
func detail(err error, fallback string) string {
	message := err.Error()
	for _, prefix := range []string{"conflict: ", "not found: ", "forbidden: ", "unauthorized: "} {
		if strings.HasPrefix(message, prefix) {
			return strings.TrimPrefix(message, prefix)
		}
	}
	return fallback
}

var errInvalidUUID = huma.Error422UnprocessableEntity("must be a valid UUID")
