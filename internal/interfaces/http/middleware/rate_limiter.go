package middleware

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"pr-management-system/internal/infrastructure/redis"
	"pr-management-system/pkg/response"
	"strings"
)

// RateLimiterMiddleware membuat middleware HTTP berbasis Redis Sliding Window.
// Membatasi request per client berdasarkan IP address dan menyematkan header standar:
// - X-RateLimit-Limit: Kuota request maksimum per window
// - X-RateLimit-Remaining: Sisa kuota request yang diizinkan
// - Retry-After: Durasi (detik) client harus menunggu sebelum request berikutnya (hanya saat 429)
func RateLimiterMiddleware(limiter *redis.RateLimiter, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := extractClientIP(r)

			result, err := limiter.Allow(r.Context(), clientIP)
			if err != nil {
				// Fail-open: jika Redis rate limiter error, log warning dan izinkan traffic
				// agar ketersediaan layanan tidak down total akibat ketergantungan Redis.
				logger.Warn("rate limiter check failed, falling open", "ip", clientIP, "error", err)
				next.ServeHTTP(w, r)
				return
			}

			// Sematkan header kuota standar RFC
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", result.Limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))

			if !result.Allowed {
				retryAfterSeconds := int(result.RetryAfter.Seconds())
				if retryAfterSeconds <= 0 {
					retryAfterSeconds = 1
				}
				w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfterSeconds))

				logger.Warn("rate limit exceeded", "client_ip", clientIP, "retry_after", retryAfterSeconds)
				response.Error(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED",
					fmt.Sprintf("Too many requests. Please retry after %d seconds.", retryAfterSeconds),
					map[string]interface{}{
						"retry_after_seconds": retryAfterSeconds,
					},
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// extractClientIP mengambil IP asli client dengan mempertimbangkan reverse proxy headers (X-Forwarded-For, X-Real-IP).
func extractClientIP(r *http.Request) string {
	// 1. Cek header X-Forwarded-For (sering digunakan oleh Nginx, Cloudflare, AWS ALB)
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		ips := strings.Split(xff, ",")
		clientIP := strings.TrimSpace(ips[0])
		if clientIP != "" {
			return clientIP
		}
	}

	// 2. Cek header X-Real-IP
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return strings.TrimSpace(xri)
	}

	// 3. Fallback ke RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}

	return r.RemoteAddr
}
