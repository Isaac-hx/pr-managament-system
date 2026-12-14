package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"pr-management-system/pkg/response"
)

// Recoverer mengembalikan middleware yang menangkap panic (runtime crash),
// mencatat stack trace secara terstruktur di logger, dan mengembalikan HTTP 500 JSON.
// Ini mencegah seluruh server HTTP mati (crash) jika terjadi uncaught nil-pointer atau error fatal.
func Recoverer(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rvr := recover(); rvr != nil {
					stack := string(debug.Stack())
					logger.Error("panic recovered in http request",
						"panic", fmt.Sprintf("%v", rvr),
						"path", r.URL.Path,
						"method", r.Method,
						"stack", stack,
					)

					response.Error(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR",
						"A critical unexpected server error occurred", nil)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
