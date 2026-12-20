package routes

import (
	"net/http"

	"insurance-claims-api/handlers"
)

func SetupRoutes(
	health *handlers.HealthHandler,
	policies *handlers.PolicyHandler,
	claims *handlers.ClaimHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", health.Home)
	mux.HandleFunc("GET /health", health.Health)

	mux.HandleFunc("GET /api/policies", policies.List)
	mux.HandleFunc("POST /api/policies", policies.Create)
	mux.HandleFunc("GET /api/policies/{id}", policies.GetByID)
	mux.HandleFunc("PATCH /api/policies/{id}", policies.UpdateStatus)
	mux.HandleFunc("PATCH /api/policies/{id}/status", policies.UpdateStatus)
	mux.HandleFunc("DELETE /api/policies/{id}", policies.Delete)

	mux.HandleFunc("GET /api/claims", claims.List)
	mux.HandleFunc("POST /api/claims", claims.Create)
	mux.HandleFunc("GET /api/claims/{id}", claims.GetByID)
	mux.HandleFunc("PATCH /api/claims/{id}", claims.UpdateStatus)
	mux.HandleFunc("PATCH /api/claims/{id}/status", claims.UpdateStatus)
	mux.HandleFunc("DELETE /api/claims/{id}", claims.Delete)

	return mux
}
