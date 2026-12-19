package routes

import (
	"net/http"

	"insurance-claims-api/handlers"
)

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", handlers.HomeHandler)
	mux.HandleFunc("GET /health", handlers.HealthHandler)
	mux.HandleFunc("GET /claims", handlers.GetClaimsHandler)
	mux.HandleFunc("GET /claims/{id}", handlers.GetClaimByIDHandler)
	mux.HandleFunc("POST /claims", handlers.CreateClaimHandler)
	mux.HandleFunc("PATCH /claims/{id}/status", handlers.UpdateClaimStatusHandler)
	mux.HandleFunc("DELETE /claims/{id}", handlers.DeleteClaimHandler)

	return mux
}
