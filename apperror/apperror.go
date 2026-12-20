package apperror

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrInvalidInput      = errors.New("invalid input")
	ErrValidation        = errors.New("validation error")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrPolicyExpired     = errors.New("policy expired")
	ErrInternal          = errors.New("internal error")
)

type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
	Err        error
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return http.StatusText(e.HTTPStatus)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NotFound(message string) *AppError {
	return &AppError{
		Code:       "NOT_FOUND",
		Message:    message,
		HTTPStatus: http.StatusNotFound,
		Err:        ErrNotFound,
	}
}

func Conflict(message string) *AppError {
	return &AppError{
		Code:       "CONFLICT",
		Message:    message,
		HTTPStatus: http.StatusConflict,
		Err:        ErrConflict,
	}
}

func InvalidInput(message string) *AppError {
	return &AppError{
		Code:       "INVALID_INPUT",
		Message:    message,
		HTTPStatus: http.StatusBadRequest,
		Err:        ErrInvalidInput,
	}
}

func Validation(message string) *AppError {
	return &AppError{
		Code:       "VALIDATION_ERROR",
		Message:    message,
		HTTPStatus: http.StatusBadRequest,
		Err:        ErrValidation,
	}
}

func Unauthorized(message string) *AppError {
	return &AppError{
		Code:       "UNAUTHORIZED",
		Message:    message,
		HTTPStatus: http.StatusUnauthorized,
		Err:        ErrUnauthorized,
	}
}

func Forbidden(message string) *AppError {
	return &AppError{
		Code:       "FORBIDDEN",
		Message:    message,
		HTTPStatus: http.StatusForbidden,
		Err:        ErrForbidden,
	}
}

func InvalidTransition(message string) *AppError {
	return &AppError{
		Code:       "INVALID_TRANSITION",
		Message:    message,
		HTTPStatus: http.StatusUnprocessableEntity,
		Err:        ErrInvalidTransition,
	}
}

func PolicyExpired(message string) *AppError {
	return &AppError{
		Code:       "POLICY_EXPIRED",
		Message:    message,
		HTTPStatus: http.StatusUnprocessableEntity,
		Err:        ErrPolicyExpired,
	}
}

func Internal(message string, err error) *AppError {
	if err == nil {
		err = ErrInternal
	}
	return &AppError{
		Code:       "INTERNAL_ERROR",
		Message:    message,
		HTTPStatus: http.StatusInternalServerError,
		Err:        err,
	}
}

func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "INTERNAL_ERROR"
	message := "internal server error"

	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.HTTPStatus > 0 {
			status = appErr.HTTPStatus
		}
		if appErr.Code != "" {
			code = appErr.Code
		}
		if status < http.StatusInternalServerError {
			message = appErr.Error()
		} else if appErr.Message != "" {
			message = appErr.Message
		}
	} else {
		switch {
		case errors.Is(err, ErrValidation), errors.Is(err, ErrInvalidInput):
			status = http.StatusBadRequest
			code = "VALIDATION_ERROR"
			message = err.Error()
		case errors.Is(err, ErrUnauthorized):
			status = http.StatusUnauthorized
			code = "UNAUTHORIZED"
			message = err.Error()
		case errors.Is(err, ErrForbidden):
			status = http.StatusForbidden
			code = "FORBIDDEN"
			message = err.Error()
		case errors.Is(err, ErrNotFound):
			status = http.StatusNotFound
			code = "NOT_FOUND"
			message = err.Error()
		case errors.Is(err, ErrConflict):
			status = http.StatusConflict
			code = "CONFLICT"
			message = err.Error()
		case errors.Is(err, ErrInvalidTransition):
			status = http.StatusUnprocessableEntity
			code = "INVALID_TRANSITION"
			message = err.Error()
		case errors.Is(err, ErrPolicyExpired):
			status = http.StatusUnprocessableEntity
			code = "POLICY_EXPIRED"
			message = err.Error()
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{
		Error: ErrorBody{
			Code:    code,
			Message: message,
		},
	})
}
