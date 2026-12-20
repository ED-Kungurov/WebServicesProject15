package main

import (
	"context"
	"errors"
	"log"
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
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := database.Open(context.Background(), cfg.DBDSN)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewPostgresUserRepository(db.DB)
	policyRepo := repository.NewPostgresPolicyRepository(db.DB)
	claimRepo := repository.NewPostgresClaimRepository(db.DB)

	policyService := services.NewPolicyService(policyRepo, userRepo)
	claimService := services.NewClaimService(claimRepo, policyRepo)

	healthHandler := handlers.NewHealthHandler(db)
	policyHandler := handlers.NewPolicyHandler(policyService)
	claimHandler := handlers.NewClaimHandler(claimService)

	srv := &http.Server{
		Addr:              cfg.Port,
		Handler:           routes.SetupRoutes(healthHandler, policyHandler, claimHandler),
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Starting %s on %s", cfg.AppName, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
