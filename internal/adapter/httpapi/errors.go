package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/alienpingu/lacard/internal/domain"
)

// apiError maps domain errors to HTTP problem responses. Unknown errors are
// logged and replaced with a generic 500 so implementation details never leak.
func apiError(ctx context.Context, log *slog.Logger, err error) error {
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

	case errors.Is(err, context.DeadlineExceeded):
		// A slow query or a saturated pool is a temporary condition, not a bug.
		if log != nil {
			log.Warn("request timed out", "error", err, "request_id", middleware.GetReqID(ctx))
		}
		return huma.Error504GatewayTimeout("the request timed out; retry shortly")

	case errors.Is(err, context.Canceled):
		// The browser navigated away or aborted the request.
		if log != nil {
			log.Info("request canceled", "request_id", middleware.GetReqID(ctx))
		}
		return huma.NewError(499, "request canceled")

	case isPoolUnavailable(err):
		if log != nil {
			log.Warn("database unavailable", "error", err, "request_id", middleware.GetReqID(ctx))
		}
		return huma.Error503ServiceUnavailable("database temporarily unavailable; retry shortly")

	default:
		if log != nil {
			log.Error("request failed", "error", err, "request_id", middleware.GetReqID(ctx))
		}
		return huma.Error500InternalServerError("internal server error")
	}
}

// isPoolUnavailable reports connection-level database failures that are worth a
// retry rather than a 500.
func isPoolUnavailable(err error) bool {
	var connectErr *pgconn.ConnectError
	if errors.As(err, &connectErr) {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return strings.HasPrefix(pgErr.Code, "08") || pgErr.Code == "53300"
	}
	return false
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
