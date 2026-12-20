package middleware

import (
	"net/http"
	"slices"
	"strings"

	"insurance-claims-api/apperror"
	"insurance-claims-api/models"
	"insurance-claims-api/services"
)

func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	secretBytes := []byte(jwtSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if rawHeader == "" {
				apperror.WriteError(w, apperror.Unauthorized("отсутствует заголовок Authorization"))
				return
			}

			parts := strings.SplitN(rawHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				apperror.WriteError(w, apperror.Unauthorized("ожидается формат Authorization: Bearer <token>"))
				return
			}

			claims, err := services.ParseJWT(strings.TrimSpace(parts[1]), secretBytes)
			if err != nil {
				apperror.WriteError(w, err)
				return
			}

			ctx := models.WithAuth(r.Context(), claims.UserID, models.UserRole(claims.Role))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth, ok := models.AuthFromContext(r.Context())
			if !ok {
				apperror.WriteError(w, apperror.Unauthorized("требуется авторизация"))
				return
			}

			if !slices.Contains(roles, string(auth.Role)) {
				apperror.WriteError(w, apperror.Forbidden("недостаточно прав доступа"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
