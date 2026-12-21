package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"insurance-claims-api/apperror"
)

type DBPinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db DBPinger
}

func NewHealthHandler(db DBPinger) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		apperror.WriteError(w, apperror.NotFound("маршрут не найден"))
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"service": "Insurance Claims API",
		"routes": []string{
			"GET /health",
			"GET /swagger",
			"GET /swagger/openapi.yaml",
			"POST /api/auth/register",
			"POST /api/auth/login",
			"GET /api/policies",
			"POST /api/policies",
			"GET /api/policies/{id}",
			"PATCH /api/policies/{id}",
			"DELETE /api/policies/{id}",
			"GET /api/claims",
			"POST /api/claims",
			"GET /api/claims/{id}",
			"PATCH /api/claims/{id}",
			"DELETE /api/claims/{id}",
		},
	})
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	if h.db != nil {
		if err := h.db.Ping(r.Context()); err != nil {
			apperror.WriteError(w, apperror.Internal("база данных недоступна", err))
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return apperror.Validation("тело запроса пустое")
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return apperror.Validation("некорректный формат JSON")
	}
	return nil
}

func parseID(r *http.Request) (int64, error) {
	raw := r.PathValue("id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, apperror.Validation("некорректный идентификатор")
	}
	return id, nil
}
