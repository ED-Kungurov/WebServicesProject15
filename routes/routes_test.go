package routes

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"insurance-claims-api/handlers"
)

func TestSwaggerEndpoints(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	router := SetupRoutes(
		handlers.NewHealthHandler(nil),
		handlers.NewAuthHandler(nil),
		handlers.NewPolicyHandler(nil),
		handlers.NewClaimHandler(nil),
		"test-secret",
		logger,
	)

	for _, path := range []string{"/swagger", "/swagger/"} {
		t.Run("GET "+path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
				t.Fatalf("Content-Type = %q, want text/html", ct)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "SwaggerUIBundle") || !strings.Contains(body, "/swagger/openapi.yaml") {
				t.Fatalf("swagger HTML missing expected bundle/url: %s", body)
			}
		})
	}

	t.Run("GET /swagger/openapi.yaml", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/swagger/openapi.yaml", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/yaml") {
			t.Fatalf("Content-Type = %q, want application/yaml", ct)
		}
		body := rec.Body.String()
		for _, want := range []string{
			"openapi: 3.0.3",
			"BearerAuth:",
			"/health:",
			"/api/auth/register:",
			"/api/auth/login:",
			"/api/policies:",
			"/api/policies/{id}:",
			"/api/claims:",
			"/api/claims/{id}:",
			"ErrorResponse:",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("openapi.yaml missing %q", want)
			}
		}
	})
}
