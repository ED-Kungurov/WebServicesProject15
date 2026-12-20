package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	defaultPingTimeout = 5 * time.Second

	defaultMaxOpenConns    = 25
	defaultMaxIdleConns    = 10
	defaultConnMaxLifetime = 30 * time.Minute
	defaultConnMaxIdleTime = 5 * time.Minute
)

// PoolConfig задаёт параметры пула соединений для *sql.DB
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// DefaultPoolConfig возвращает базовые настройки пула соединений для PostgreSQL
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxOpenConns:    defaultMaxOpenConns,
		MaxIdleConns:    defaultMaxIdleConns,
		ConnMaxLifetime: defaultConnMaxLifetime,
		ConnMaxIdleTime: defaultConnMaxIdleTime,
	}
}

func (p PoolConfig) validate() error {
	if p.MaxOpenConns < 0 {
		return errors.New("max open connections must not be negative")
	}
	if p.MaxIdleConns < 0 {
		return errors.New("max idle connections must not be negative")
	}
	if p.MaxOpenConns > 0 && p.MaxIdleConns > p.MaxOpenConns {
		return errors.New("max idle connections must not exceed max open connections")
	}
	if p.ConnMaxLifetime < 0 {
		return errors.New("connection max lifetime must not be negative")
	}
	if p.ConnMaxIdleTime < 0 {
		return errors.New("connection max idle time must not be negative")
	}
	return nil
}

// DB оборачивает *sql.DB и добавляет метод Ping с контекстом для health-check
type DB struct {
	*sql.DB
}

// Open подключается к PostgreSQL через драйвер pgx/v5/stdlib с базовыми
// настройками пула и проверяет соединение вызовом Ping
func Open(ctx context.Context, dsn string) (*DB, error) {
	return OpenWithPool(ctx, dsn, DefaultPoolConfig())
}

// OpenWithPool подключается к PostgreSQL с заданными настройками пула и проверяет соединение
func OpenWithPool(ctx context.Context, dsn string, pool PoolConfig) (*DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("database DSN must not be empty")
	}
	if err := pool.validate(); err != nil {
		return nil, err
	}

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	sqlDB.SetMaxOpenConns(pool.MaxOpenConns)
	sqlDB.SetMaxIdleConns(pool.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(pool.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(pool.ConnMaxIdleTime)

	db := &DB{DB: sqlDB}
	if err := db.Ping(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}

	return db, nil
}

// Ping проверяет доступность БД с учётом ctx. Если у ctx нет дедлайна
// задаётся таймаут по умолчанию, чтобы health-check не зависал бесконечно
func (db *DB) Ping(ctx context.Context) error {
	if db == nil || db.DB == nil {
		return errors.New("database is not initialized")
	}
	if ctx == nil {
		return errors.New("context must not be nil")
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultPingTimeout)
		defer cancel()
	}

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}
	return nil
}
