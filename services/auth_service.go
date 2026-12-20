package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"insurance-claims-api/apperror"
	"insurance-claims-api/dto"
	"insurance-claims-api/models"
	"insurance-claims-api/repository"
)

type TokenClaims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	userRepo  repository.UserRepository
	jwtSecret []byte
	jwtTTL    time.Duration
}

func NewAuthService(userRepo repository.UserRepository, jwtSecret string, jwtTTL time.Duration) *AuthService {
	if jwtTTL <= 0 {
		jwtTTL = 24 * time.Hour
	}
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
		jwtTTL:    jwtTTL,
	}
}

func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (dto.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return dto.AuthResponse{}, apperror.Validation(err.Error())
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return dto.AuthResponse{}, apperror.Conflict("пользователь с таким email уже существует")
	}
	if !errors.Is(err, apperror.ErrNotFound) {
		return dto.AuthResponse{}, err
	}

	role := models.RoleClient
	if rawRole := strings.TrimSpace(req.Role); rawRole != "" {
		role = models.UserRole(rawRole)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.AuthResponse{}, apperror.Internal("ошибка хеширования пароля", err)
	}

	created, err := s.userRepo.Create(ctx, models.User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         role,
	})
	if err != nil {
		return dto.AuthResponse{}, err
	}

	token, err := s.generateToken(created)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	return dto.AuthResponse{
		Token: token,
		User:  dto.NewUserResponse(created),
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (dto.AuthResponse, error) {
	if err := req.Validate(); err != nil {
		return dto.AuthResponse{}, apperror.Validation(err.Error())
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			return dto.AuthResponse{}, apperror.Unauthorized("неверный email или пароль")
		}
		return dto.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return dto.AuthResponse{}, apperror.Unauthorized("неверный email или пароль")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	return dto.AuthResponse{
		Token: token,
		User:  dto.NewUserResponse(user),
	}, nil
}

func (s *AuthService) generateToken(user models.User) (string, error) {
	if len(s.jwtSecret) == 0 {
		return "", apperror.Internal("JWT секрет не настроен", nil)
	}

	now := time.Now()
	claims := TokenClaims{
		UserID: user.ID,
		Role:   string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(user.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", apperror.Internal("ошибка создания токена", err)
	}
	return signed, nil
}

func ParseJWT(tokenStr string, secret []byte) (*TokenClaims, error) {
	if len(secret) == 0 || strings.TrimSpace(tokenStr) == "" {
		return nil, apperror.Unauthorized("недействительный токен")
	}

	claims := &TokenClaims{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(t *jwt.Token) (any, error) {
			return secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !token.Valid {
		return nil, apperror.Unauthorized("недействительный или истёкший токен")
	}

	if claims.UserID <= 0 || !models.UserRole(claims.Role).IsValid() {
		return nil, apperror.Unauthorized("некорректные данные токена")
	}

	return claims, nil
}
