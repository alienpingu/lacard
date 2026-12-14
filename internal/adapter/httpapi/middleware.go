package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/alienpingu/lacard/internal/platform/ratelimit"
)

const sessionCookieName = "lacard_session"

type identityCtxKey struct{}

func identityFrom(ctx context.Context) (app.Identity, bool) {
	identity, ok := ctx.Value(identityCtxKey{}).(app.Identity)
	return identity, ok
}

func requireIdentity(ctx context.Context) (app.Identity, error) {
	identity, ok := identityFrom(ctx)
	if !ok {
		return app.Identity{}, domain.ErrUnauthorized
	}
	return identity, nil
}

// authMiddleware resolves a bearer token or session cookie into an identity.
// Invalid credentials do not abort public endpoints (a stale cookie must not
// prevent login); protected handlers call requireIdentity and return 401.
func authMiddleware(log *slog.Logger, auth *app.AuthService, publicURL *url.URL) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if auth == nil || !strings.HasPrefix(r.URL.Path, "/api/v1/") {
				next.ServeHTTP(w, r)
				return
			}

			raw := bearerToken(r)
			if raw == "" {
				if cookie, err := r.Cookie(sessionCookieName); err == nil {
					raw = cookie.Value
				}
			}
			if raw == "" {
				next.ServeHTTP(w, r)
				return
			}

			identity, err := auth.Authenticate(r.Context(), raw)
			if err != nil {
				if errors.Is(err, domain.ErrUnauthorized) {
					next.ServeHTTP(w, r)
					return
				}
				log.Error("authentication lookup failed", "error", err)
				writeProblem(r.Context(), w, http.StatusInternalServerError, "internal server error")
				return
			}

			// CSRF defense for cookie-authenticated state changes. SameSite=Lax
			// already blocks most cases; this covers explicit cross-origin calls.
			if identity.Kind == domain.AuthKindSession && isUnsafeMethod(r.Method) && !sameOrigin(r, publicURL) {
				writeProblem(r.Context(), w, http.StatusForbidden, "cross-origin request rejected")
				return
			}

			ctx := context.WithValue(r.Context(), identityCtxKey{}, identity)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func rateLimitMiddleware(limiters map[string]*ratelimit.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limiter, ok := limiters[r.Method+" "+r.URL.Path]; ok {
				if !limiter.Allow(clientIP(r)) {
					w.Header().Set("Retry-After", "60")
					writeProblem(r.Context(), w, http.StatusTooManyRequests, "too many requests; try again shortly")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if header == "" {
		return ""
	}
	scheme, value, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(value)
}

func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func sameOrigin(r *http.Request, publicURL *url.URL) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	if publicURL == nil {
		return false
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	// The request host is the origin the browser actually used (nginx forwards
	// Host). This also covers localhost vs 127.0.0.1.
	if strings.EqualFold(parsed.Host, r.Host) {
		return true
	}
	return strings.EqualFold(parsed.Scheme, publicURL.Scheme) &&
		strings.EqualFold(parsed.Host, publicURL.Host)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func writeProblem(ctx context.Context, w http.ResponseWriter, status int, detail string) {
	body := map[string]any{
		"title":  http.StatusText(status),
		"status": status,
		"detail": detail,
	}
	if id := middleware.GetReqID(ctx); id != "" {
		body["request_id"] = id
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func sessionCookie(raw string, expires time.Time, secure bool) http.Cookie {
	return http.Cookie{
		Name:     sessionCookieName,
		Value:    raw,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func expiredSessionCookie(secure bool) http.Cookie {
	return http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}
