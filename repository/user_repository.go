package repository

import (
	"context"
	"database/sql"

	"insurance-claims-api/models"
)

// UserRepository - интерфейс работы с таблицей users
type UserRepository interface {
	Create(ctx context.Context, user models.User) (models.User, error)
	GetByID(ctx context.Context, id int64) (models.User, error)
	GetByEmail(ctx context.Context, email string) (models.User, error)
}

// PostgresUserRepository - реализация UserRepository через database/sql
type PostgresUserRepository struct {
	db *sql.DB
}

// NewPostgresUserRepository создаёт репозиторий пользователей для Postgres
func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user models.User) (models.User, error) {
	role := user.Role
	if role == "" {
		role = models.RoleClient
	}

	const query = `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, $2, $3)
		RETURNING id, email, password_hash, role, created_at`

	created, err := scanUser(r.db.QueryRowContext(ctx, query, user.Email, user.PasswordHash, role))
	if err != nil {
		return models.User{}, mapQueryError(
			err,
			"create user",
			"пользователь не найден",
			"пользователь с таким email уже существует",
			"",
		)
	}
	return created, nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id int64) (models.User, error) {
	const query = `
		SELECT id, email, password_hash, role, created_at
		FROM users
		WHERE id = $1`

	user, err := scanUser(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return models.User{}, mapQueryError(err, "get user by id", "пользователь не найден", "", "")
	}
	return user, nil
}

func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (models.User, error) {
	const query = `
		SELECT id, email, password_hash, role, created_at
		FROM users
		WHERE email = $1`

	user, err := scanUser(r.db.QueryRowContext(ctx, query, email))
	if err != nil {
		return models.User{}, mapQueryError(err, "get user by email", "пользователь не найден", "", "")
	}
	return user, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(scanner rowScanner) (models.User, error) {
	var user models.User
	var role string

	err := scanner.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&role,
		&user.CreatedAt,
	)
	if err != nil {
		return models.User{}, err
	}
	user.Role = models.UserRole(role)
	return user, nil
}
