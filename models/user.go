package models

import "time"

// UserRole - роль пользователя (client или adjuster)
type UserRole string

const (
	RoleClient   UserRole = "client"
	RoleAdjuster UserRole = "adjuster"
)

func (r UserRole) IsValid() bool {
	return r == RoleClient || r == RoleAdjuster
}

// User - строка из таблицы users
type User struct {
	ID           int64
	Email        string
	PasswordHash string `json:"-"`
	Role         UserRole
	CreatedAt    time.Time
}
