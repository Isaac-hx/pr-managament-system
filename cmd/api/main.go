package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"pr-management-system/internal/application"
	"pr-management-system/internal/infrastructure/config"
	"pr-management-system/internal/infrastructure/logger"
	"pr-management-system/internal/infrastructure/postgres"
	interfacesHttp "pr-management-system/internal/interfaces/http"
	"pr-management-system/internal/interfaces/http/handler"
	"syscall"
	"time"

	_ "pr-management-system/docs"
)

// @title           Purchase Request Management API
// @version         1.0
// @description     RESTful API service untuk manajemen Purchase Request (PR) dengan Domain-Driven Design (DDD) dan Clean Architecture.
// @contact.name    Backend Engineering Team
// @contact.email   dimasanandariyadi@gmail.com
// @license.name    MIT
// @host            localhost:8080
// @BasePath        /
// @schemes         http https
func main() {
	// -------------------------------------------------------------
	// 1. Inisialisasi Konfigurasi & Structured Logger
	// -------------------------------------------------------------
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	//setup logger, dimana saat levelnya adalah development, maka dia akan menampilkan semua log,
	//sedangkan saat production, dia hanya akan menampilkan log dengan level info, warn, error, dan fatal
	appLogger := logger.InitLogger(cfg.App.Environment)
	appLogger.Info("starting application",
		"app", cfg.App.Name,
		"env", cfg.App.Environment,
		"port", cfg.App.Port,
	)

	// Context untuk inisialisasi koneksi infrastruktur
	//initCtx dibuat untuk memastikan semua proses berjalan dibawah 10 detik
	//jika lebih dari 10 detik, maka context akan di-cancel dan proses akan berhenti
	//defer initCancel() digunakan untuk membatalkan context setelah selesai
	initCtx, initCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer initCancel()

	// -------------------------------------------------------------
	// 2. Inisialisasi Infrastruktur: PostgreSQL (pgxpool)
	// -------------------------------------------------------------
	dbPool, err := postgres.NewPostgresPool(initCtx, &cfg.Database)
	if err != nil {
		appLogger.Error("failed to connect to postgresql", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()
	appLogger.Info("connected to postgresql successfully", "host", cfg.Database.Host, "db", cfg.Database.Name)

	// -------------------------------------------------------------
	// 3. Inisialisasi Infrastruktur: Redis
	// -------------------------------------------------------------
	// redisClient, err := redis.NewRedisClient(initCtx, &cfg.Redis)
	// if err != nil {
	// 	appLogger.Error("failed to connect to redis", "error", err)
	// 	os.Exit(1)
	// }
	// defer redisClient.Close()
	// appLogger.Info("connected to redis successfully", "host", cfg.Redis.Host, "port", cfg.Redis.Port)

	// -------------------------------------------------------------
	// 4. Dependency Injection (Manual Wiring)
	// -------------------------------------------------------------
	// Layer Infrastructure

	//Add layer infrastructure
	companyRepo := postgres.NewCompanyRepository(dbPool)
	userRepo := postgres.NewUserRepository(dbPool)
	prDetailRepo := postgres.NewPurchaseRequestDetailRepo(dbPool)
	prRepo := postgres.NewPRRepository(dbPool)
	//Add layer services/application (usecase)
	companyService := application.NewServiceCompany(companyRepo, appLogger)
	userService := application.NewUserService(appLogger, userRepo)
	prDetailService := application.NewPRDetailService(appLogger, prDetailRepo)
	prService := application.NewPRService(prRepo, companyRepo, userRepo, *prDetailService, prDetailRepo, appLogger, dbPool)
	//Add layer adapters (HTTP)
	companyHandler := handler.NewCompanyHandler(*companyService, appLogger)
	userHandler := handler.NewUserHandler(*userService, appLogger)
	prDetailHandler := handler.NewPRDetailHandler(*prDetailService, appLogger)
	prHandler := handler.NewPRHandler(prService, appLogger)
	router := interfacesHttp.NewRouter(companyHandler, prDetailHandler, prHandler, userHandler, appLogger)
	// -------------------------------------------------------------
	// 5. Inisialisasi HTTP Server dengan Production Timeouts
	// -------------------------------------------------------------
	server := &http.Server{
		Addr:         ":" + cfg.App.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,  // Batas waktu membaca seluruh request (mencegah Slowloris attack)
		WriteTimeout: 15 * time.Second,  // Batas waktu menulis respon balik ke client
		IdleTimeout:  120 * time.Second, // Waktu idle koneksi keep-alive
	}

	// Channel untuk menangkap error fatal saat server listen
	serverErrors := make(chan error, 1)

	// Jalankan server di goroutine terpisah
	go func() {
		appLogger.Info("http server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// -------------------------------------------------------------
	// 6. Graceful Shutdown
	// -------------------------------------------------------------
	// Menangkap sinyal OS (SIGINT = Ctrl+C, SIGTERM = Docker/K8s stop signal)
	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		appLogger.Error("server failed unexpectedly", "error", err)
		os.Exit(1)

	case sig := <-shutdownSignal:
		appLogger.Info("shutdown signal received, initiating graceful shutdown", "signal", sig.String())

		// Berikan deadline bagi server untuk menyelesaikan request yang masih in-flight
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			appLogger.Error("failed to gracefully shutdown http server; forcing close", "error", err)
			_ = server.Close()
		} else {
			appLogger.Info("http server stopped cleanly")
		}

		// Resource database & redis ditutup rapi via defer di atas
		appLogger.Info("application shutdown complete")
	}
}
