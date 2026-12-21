package apperror

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrorConstructorsAndUnwrap(t *testing.T) {
	tests := []struct {
		name       string
		err        *AppError
		wantTarget error
		wantStatus int
	}{
		{name: "not found", err: NotFound("claim not found"), wantTarget: ErrNotFound, wantStatus: http.StatusNotFound},
		{name: "conflict", err: Conflict("duplicate"), wantTarget: ErrConflict, wantStatus: http.StatusConflict},
		{name: "invalid input", err: InvalidInput("invalid input"), wantTarget: ErrInvalidInput, wantStatus: http.StatusBadRequest},
		{name: "validation", err: Validation("field is required"), wantTarget: ErrValidation, wantStatus: http.StatusBadRequest},
		{name: "unauthorized", err: Unauthorized("authentication required"), wantTarget: ErrUnauthorized, wantStatus: http.StatusUnauthorized},
		{name: "forbidden", err: Forbidden("access denied"), wantTarget: ErrForbidden, wantStatus: http.StatusForbidden},
		{name: "internal default", err: Internal("failure", nil), wantTarget: ErrInternal, wantStatus: http.StatusInternalServerError},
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

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, NotFound("policy not found"))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	var body ErrorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if body.Error.Code != "NOT_FOUND" || body.Error.Message != "policy not found" {
		t.Fatalf("unexpected body: %+v", body)
	}
}
