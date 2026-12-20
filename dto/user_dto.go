package dto

import (
	"strings"
	"time"

	"insurance-claims-api/models"
)

const (
	minPasswordLength = 8
	maxPasswordBytes = 72
)

// RegisterRequest содержит данные для регистрации пользователя
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role,omitempty"`
}

func (r RegisterRequest) Validate() error {
	errs := make(ValidationErrors)

	if msg := validateEmail(r.Email); msg != "" {
		errs["email"] = msg
	}
	if r.Password == "" {
		errs["password"] = "is required"
	} else if len([]rune(r.Password)) < minPasswordLength {
		errs["password"] = "must be at least 8 characters"
	} else if len(r.Password) > maxPasswordBytes {
		errs["password"] = "must not exceed 72 bytes"
	}
	if role := strings.TrimSpace(r.Role); role != "" {
		if !models.UserRole(role).IsValid() {
			errs["role"] = "must be one of: client, adjuster"
		}
	}

	return errs.result()
}

// LoginRequest содержит данные для входа пользователя
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r LoginRequest) Validate() error {
	errs := make(ValidationErrors)

	if msg := validateEmail(r.Email); msg != "" {
		errs["email"] = msg
	}
	if r.Password == "" {
		errs["password"] = "is required"
	}

	return errs.result()
}

// UserResponse — публичное представление models.User без PasswordHash
type UserResponse struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"createdAt"`
}

// AuthResponse возвращается после успешной регистрации или входа
type AuthResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

func NewUserResponse(u models.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		Role:      string(u.Role),
		CreatedAt: u.CreatedAt,
	}
}
