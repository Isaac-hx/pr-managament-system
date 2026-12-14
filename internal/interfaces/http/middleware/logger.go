package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// responseWriterInterceptor membungkus http.ResponseWriter untuk merekam status code yang dikirim.
type responseWriterInterceptor struct {
	http.ResponseWriter
	statusCode int
}

func (w *responseWriterInterceptor) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

// RequestLogger menghasilkan middleware structured logging menggunakan log/slog.
// Mencatat Request ID, HTTP Method, Path, Status Code, IP Address, dan Latency.
func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Buat atau ambil Request ID untuk distributed tracing
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = uuid.New().String()
			}
			w.Header().Set("X-Request-ID", requestID)

			interceptor := &responseWriterInterceptor{
				ResponseWriter: w,
				statusCode:     http.StatusOK, // default status jika WriteHeader tidak dipanggil eksplisit
			}

			next.ServeHTTP(interceptor, r)

			latency := time.Since(start)

			logger.Info("http request handled",
				"request_id", requestID,
				"method", r.Method,
				"path", r.URL.Path,
				"status", interceptor.statusCode,
				"latency_ms", latency.Milliseconds(),
				"client_ip", r.RemoteAddr,
				"user_agent", r.UserAgent(),
			)
		})
	}
}
