package routes

import (
	"log/slog"
	"net/http"

	"insurance-claims-api/handlers"
	"insurance-claims-api/middleware"
	"insurance-claims-api/models"
)

func SetupRoutes(
	health *handlers.HealthHandler,
	auth *handlers.AuthHandler,
	policies *handlers.PolicyHandler,
	claims *handlers.ClaimHandler,
	jwtSecret string,
	logger *slog.Logger,
) http.Handler {
	mux := http.NewServeMux()

	authMW := middleware.AuthMiddleware(jwtSecret)
	adjusterOnly := middleware.RequireRole(string(models.RoleAdjuster))

	protected := func(fn http.HandlerFunc) http.Handler {
		return authMW(fn)
	}
	adjuster := func(fn http.HandlerFunc) http.Handler {
		return authMW(adjusterOnly(fn))
	}

	mux.HandleFunc("GET /", health.Home)
	mux.HandleFunc("GET /health", health.Health)
	mux.HandleFunc("GET /swagger", swaggerUIHandler)
	mux.HandleFunc("GET /swagger/", swaggerUIHandler)
	mux.HandleFunc("GET /swagger/openapi.yaml", openAPISpecHandler)

	mux.HandleFunc("POST /api/auth/register", auth.Register)
	mux.HandleFunc("POST /api/auth/login", auth.Login)

	mux.Handle("GET /api/policies", protected(policies.List))
	mux.Handle("POST /api/policies", protected(policies.Create))
	mux.Handle("GET /api/policies/{id}", protected(policies.GetByID))
	mux.Handle("PATCH /api/policies/{id}", protected(policies.UpdateStatus))
	mux.Handle("PATCH /api/policies/{id}/status", protected(policies.UpdateStatus))
	mux.Handle("DELETE /api/policies/{id}", protected(policies.Delete))

	mux.Handle("GET /api/claims", protected(claims.List))
	mux.Handle("POST /api/claims", protected(claims.Create))
	mux.Handle("GET /api/claims/{id}", protected(claims.GetByID))
	mux.Handle("PATCH /api/claims/{id}", adjuster(claims.UpdateStatus))
	mux.Handle("PATCH /api/claims/{id}/status", adjuster(claims.UpdateStatus))
	mux.Handle("DELETE /api/claims/{id}", protected(claims.Delete))

	var handler http.Handler = mux
	handler = middleware.Recoverer(logger)(handler)
	handler = middleware.RequestLogger(logger)(handler)

	return handler
}
