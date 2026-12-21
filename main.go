package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"insurance-claims-api/config"
	"insurance-claims-api/database"
	"insurance-claims-api/handlers"
	"insurance-claims-api/repository"
	"insurance-claims-api/routes"
	"insurance-claims-api/services"
	sqlmigrations "insurance-claims-api/sql"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Error("config error", "err", err)
		os.Exit(1)
	}

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 30*time.Second)
	db, err := database.Open(startupCtx, cfg.DBDSN)
	if err != nil {
		cancelStartup()
		logger.Error("database error", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Migrate(startupCtx, sqlmigrations.UpMigrations); err != nil {
		cancelStartup()
		logger.Error("migration error", "err", err)
		os.Exit(1)
	}
	cancelStartup()
	logger.Info("database migrations applied")

	userRepo := repository.NewPostgresUserRepository(db.DB)
	policyRepo := repository.NewPostgresPolicyRepository(db.DB)
	claimRepo := repository.NewPostgresClaimRepository(db.DB)

	authService := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTTTL)
	policyService := services.NewPolicyService(policyRepo, userRepo)
	claimService := services.NewClaimService(claimRepo, policyRepo)

	healthHandler := handlers.NewHealthHandler(db)
	authHandler := handlers.NewAuthHandler(authService)
	policyHandler := handlers.NewPolicyHandler(policyService)
	claimHandler := handlers.NewClaimHandler(claimService)

	srv := &http.Server{
		Addr:              cfg.Port,
		Handler:           routes.SetupRoutes(healthHandler, authHandler, policyHandler, claimHandler, cfg.JWTSecret, logger),
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("server starting", "app", cfg.AppName, "addr", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", "err", err)
	}
}
