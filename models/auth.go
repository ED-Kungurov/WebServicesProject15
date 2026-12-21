package models

import "context"

type authContextKey struct{}

type AuthInfo struct {
	UserID int64
  Role   UserRole
}

func WithAuth(ctx context.Context, userID int64, role UserRole) context.Context {
	return context.WithValue(ctx, authContextKey{}, AuthInfo{
		UserID: userID,
		Role:   role,
	})
}

func AuthFromContext(ctx context.Context) (AuthInfo, bool) {
	if ctx == nil {
		return AuthInfo{}, false
	}
	info, ok := ctx.Value(authContextKey{}).(AuthInfo)
	return info, ok
}
