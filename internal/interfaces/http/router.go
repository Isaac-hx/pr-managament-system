package interfacesHttp

import (
	"log/slog"
	"net/http"
	"pr-management-system/internal/interfaces/http/handler"
	appmiddleware "pr-management-system/internal/interfaces/http/middleware"
	"pr-management-system/pkg/response"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// Mengapa memilih Chi daripada Gin untuk arsitektur ini?
// 1. 100% Idiomatik Go: Chi sepenuhnya kompatibel dengan standar library `net/http` (`http.Handler`, `http.ResponseWriter`, `*http.Request`).
// 2. Zero Vendor Lock-in: Handler tidak terkunci pada struct khusus seperti `*gin.Context`, sehingga memudahkan pengujian dan migrasi.
// 3. Ringan & Cepat: Chi tidak menambahkan abstraksi berat atau refleksi runtime yang berlebihan, sangat cocok untuk Clean Architecture & DDD.
// 4. Komposabilitas Middleware: Ekosistem middleware standar Go dapat langsung dipasang tanpa perlu adapter tambahan.

// NewRouter menginisialisasi router Chi, middleware global, dan route endpoints.
func NewRouter(
	companyHandler *handler.CompanyHandler,
	prDetailHandler *handler.PRDetailHandler,
	prHandler *handler.PRHandler,
	userHandler *handler.UserHandler,
	logger *slog.Logger,
) http.Handler {
	r := chi.NewRouter()

	// -------------------------------------------------------------
	// Global Middlewares
	// -------------------------------------------------------------
	r.Use(chimiddleware.RealIP)
	r.Use(appmiddleware.Recoverer(logger))
	r.Use(appmiddleware.RequestLogger(logger))

	// CORS Configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Request-ID"},
		ExposedHeaders:   []string{"Link", "X-RateLimit-Limit", "X-RateLimit-Remaining", "Retry-After"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health Check Route (untuk Docker / Kubernetes Liveness & Readiness probe)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "Service is healthy and ready", map[string]string{
			"status": "UP",
		})
	})

	// Swagger API Docs
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// -------------------------------------------------------------
	// Rate-Limited Routes
	// -------------------------------------------------------------
	r.Group(func(api chi.Router) {
		// if rateLimiter != nil {
		// 	api.Use(appmiddleware.RateLimiterMiddleware(rateLimiter, logger))
		// }

		// API v1 Endpoints
		api.Route("/api/v1", func(v1 chi.Router) {
			v1.Route("/company", func(companyRouter chi.Router) {
				companyRouter.Post("/", companyHandler.CreateCompany)
				companyRouter.Get("/{company_id}", companyHandler.FindCompanyByID)
				companyRouter.Get("/", companyHandler.FindAllCompanies)
			})
			v1.Route("/user", func(userRouter chi.Router) {
				userRouter.Post("/", userHandler.CreateUser)
				userRouter.Get("/{user_id}", userHandler.FindByUserID)
				userRouter.Get("/", userHandler.FindAllUsers)
			})
			v1.Route("/purchase-request", func(prRouter chi.Router) {
				prRouter.Post("/", prHandler.CreatePR)
				prRouter.Get("/", prHandler.FetchAllPR)
				prRouter.Get("/{pr_id}", prHandler.FetchAllPRWithDetails)
			})
			v1.Route("/pr-detail", func(prDetailRouter chi.Router) {
				prDetailRouter.Post("/batch", prDetailHandler.CreatePRBatch)
			})
		})

		// Redirect Endpoint: GET /:code
	})

	return r
}
