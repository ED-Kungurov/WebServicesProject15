package models

import "time"

// UserRole описывает роль пользователя для разграничения доступа
type UserRole string

const (
	RoleClient   UserRole = "client"
	RoleAdjuster UserRole = "adjuster"
)

func (r UserRole) IsValid() bool {
	return r == RoleClient || r == RoleAdjuster
}

// User соответствует таблице users
type User struct {
	ID           int64
	Email        string
	PasswordHash string `json:"-"`
	Role         UserRole
	CreatedAt    time.Time
}
