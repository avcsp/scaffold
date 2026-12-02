package middleware

import (
	"net/http"
	"strings"

	"scaffold/internal/config"
	"scaffold/internal/engine"
)

// CORS returns a middleware that handles Cross-Origin Resource Sharing.
//
// Configuration via env vars:
//   - CORS_ORIGINS: comma-separated allowed origins (default "*")
//   - CORS_METHODS: comma-separated allowed methods (default "GET,POST,PUT,PATCH,DELETE,OPTIONS")
//   - CORS_HEADERS: comma-separated allowed headers (default "Content-Type,Authorization")
//   - CORS_MAX_AGE: preflight cache duration in seconds (default "86400")
func CORS(next engine.HandlerFunc) engine.HandlerFunc {
	origins := config.Getenv("CORS_ORIGINS", "*")
	methods := config.Getenv("CORS_METHODS", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
	headers := config.Getenv("CORS_HEADERS", "Content-Type,Authorization")
	maxAge := config.Getenv("CORS_MAX_AGE", "86400")

	allowedOrigins := strings.Split(origins, ",")
	for i := range allowedOrigins {
		allowedOrigins[i] = strings.TrimSpace(allowedOrigins[i])
	}

	return func(c *engine.Context) {
		origin := c.Request.Header.Get("Origin")
		allowed := matchOrigin(origin, allowedOrigins)

		if allowed != "" {
			c.Header("Access-Control-Allow-Origin", allowed)
			c.Header("Access-Control-Allow-Methods", methods)
			c.Header("Access-Control-Allow-Headers", headers)
			c.Header("Access-Control-Max-Age", maxAge)
			if allowed != "*" {
				c.Header("Access-Control-Allow-Credentials", "true")
			}
		}

		// Handle preflight
		if c.Request.Method == http.MethodOptions {
			c.Status(http.StatusNoContent)
			return
		}

		next(c)
	}
}

// CORSHandler wraps an http.Handler with CORS, for use at the http.Handler
// level (e.g. wrapping the entire mux alongside Recovery).
func CORSHandler(next http.Handler) http.Handler {
	wrapped := CORS(func(c *engine.Context) {
		next.ServeHTTP(c.Writer, c.Request)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped(engine.New(w, r))
	})
}

func matchOrigin(origin string, allowed []string) string {
	for _, a := range allowed {
		if a == "*" {
			return "*"
		}
		if strings.EqualFold(a, origin) {
			return origin
		}
	}
	return ""
}
