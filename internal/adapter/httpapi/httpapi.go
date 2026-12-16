// Package httpapi wires the HTTP router, middleware, and API endpoints.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/platform/buildinfo"
	"github.com/alienpingu/lacard/internal/platform/ratelimit"
)

// Pinger is the small database surface the readiness probe needs.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Deps contains the dependencies of the HTTP adapter.
type Deps struct {
	Logger        *slog.Logger
	DB            Pinger
	Auth          *app.AuthService
	Boards        *app.BoardService
	Content       *app.ContentService
	Realtime      *app.RealtimeService
	Facilitation  *app.FacilitationService
	Cursors       *app.CursorService
	Chat          *app.ChatService
	MemberTags    *app.MemberTagService
	Spaces        *app.SpaceService
	Invites       *app.InviteService
	Notifications *app.NotificationService
	Push          *app.PushService
	PublicURL     *url.URL
	CookieSecure  bool
}

// NewRouter builds the complete HTTP handler. Application endpoints live under
// /api/v1; operational endpoints stay outside the versioned prefix.
func NewRouter(deps Deps) http.Handler {
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}

	r := chi.NewRouter()
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(securityHeaders)
	r.Use(requestLogger(deps.Logger))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"version": buildinfo.Version,
		})
	})

	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if deps.DB == nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		if err := deps.DB.Ping(req.Context()); err != nil {
			deps.Logger.Warn("readiness check failed", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	// Huma serves the typed API and generates the OpenAPI document. Mounting it
	// on a subrouter keeps the operational endpoints cleanly separated.
	apiRouter := chi.NewRouter()
	apiRouter.Use(rateLimitMiddleware(authRateLimiters()))
	apiRouter.Use(authMiddleware(deps.Logger, deps.Auth, deps.PublicURL))

	cfg := huma.DefaultConfig("LaCard API", buildinfo.Version)
	cfg.Servers = []*huma.Server{{URL: "/api"}}
	// Skip Huma's schema-link transformer: API clients get plain JSON without
	// "$schema" members and Link headers.
	cfg.CreateHooks = nil
	cfg.Transformers = nil
	cfg.OnAddOperation = nil
	api := humachi.New(apiRouter, cfg)

	if deps.Auth != nil {
		registerAuthRoutes(api, deps)
		registerAdminRoutes(api, deps)
	}
	if deps.Boards != nil {
		registerBoardRoutes(api, deps)
	}
	if deps.Content != nil {
		registerColumnRoutes(api, deps)
		registerCardRoutes(api, deps)
		registerCardTemplateRoutes(api, deps)
		registerChecklistRoutes(api, deps)
		registerCommentRoutes(api, deps)
		registerTagRoutes(api, deps)
	}
	if deps.Realtime != nil {
		registerRealtimeRoutes(api, deps)
	}
	if deps.Facilitation != nil {
		registerFacilitationRoutes(api, deps)
	}
	if deps.Cursors != nil {
		registerCursorRoutes(api, deps)
	}
	if deps.Chat != nil {
		registerChatRoutes(api, deps)
	}
	if deps.MemberTags != nil {
		registerMemberTagRoutes(api, deps)
	}
	if deps.Spaces != nil {
		registerSpaceRoutes(api, deps)
	}
	if deps.Invites != nil {
		registerInviteRoutes(api, deps)
	}
	if deps.Notifications != nil {
		registerNotificationRoutes(api, deps)
		registerPushRoutes(api, deps)
	}

	r.Mount("/api", apiRouter)

	return r
}

func authRateLimiters() map[string]*ratelimit.Limiter {
	return map[string]*ratelimit.Limiter{
		"POST /api/v1/auth/login":  ratelimit.New(10, time.Minute),
		"POST /api/v1/auth/token":  ratelimit.New(10, time.Minute),
		"POST /api/v1/auth/tokens": ratelimit.New(30, time.Minute),
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func requestLogger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			requestID := middleware.GetReqID(r.Context())
			if requestID != "" {
				ww.Header().Set("X-Request-Id", requestID)
			}

			next.ServeHTTP(ww, r)

			log.Info("http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"bytes", ww.BytesWritten(),
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", requestID,
				"remote", r.RemoteAddr,
			)
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
