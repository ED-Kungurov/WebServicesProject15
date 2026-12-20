package apperror

import (
	"errors"
	"net/http"
	"testing"
)

func TestErrorConstructorsAndUnwrap(t *testing.T) {
	tests := []struct {
		name       string
		err        *AppError
		wantTarget error
		wantStatus int
	}{
		{name: "not found", err: NotFound("заявка не найдена"), wantTarget: ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "conflict", err: Conflict("дубликат"), wantTarget: ErrConflict, wantStatus: http.StatusConflict},
		{name: "invalid input", err: InvalidInput("некорректные данные"), wantTarget: ErrInvalidInput, wantStatus: http.StatusBadRequest},
		{name: "unauthorized", err: Unauthorized("требуется вход"), wantTarget: ErrUnauthorized, wantStatus: http.StatusUnauthorized},
		{name: "forbidden", err: Forbidden("нет доступа"), wantTarget: ErrForbidden, wantStatus: http.StatusForbidden},
		{name: "internal default", err: Internal("сбой", nil), wantTarget: ErrInternal, wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !errors.Is(tc.err, tc.wantTarget) {
				t.Errorf("errors.Is(%v, %v) = false, want true", tc.err, tc.wantTarget)
			}
			if tc.err.HTTPStatus != tc.wantStatus {
				t.Errorf("HTTPStatus = %d, want %d", tc.err.HTTPStatus, tc.wantStatus)
			}
			if tc.err.Error() == "" {
				t.Error("expected non-empty error message")
			}
		})
	}
}
