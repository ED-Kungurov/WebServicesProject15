package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"insurance-claims-api/apperror"
)

const (
	pgCodeUniqueViolation     = "23505"
	pgCodeForeignKeyViolation = "23503"
	pgCodeCheckViolation      = "23514"
	pgCodeInvalidTextRepr     = "22P02"
)

// mapQueryError превращает sql.ErrNoRows и частые ошибки Postgres в наши доменные ошибки
func mapQueryError(err error, op, notFoundMsg, conflictMsg, fkMsg string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound(notFoundMsg)
	}
	return mapPgError(err, op, conflictMsg, fkMsg, false)
}

// mapDeleteError маппит ошибки DELETE - тут нарушение FK значит, что запись ещё где-то используется
func mapDeleteError(err error, op, fkConflictMsg string) error {
	return mapPgError(err, op, "", fkConflictMsg, true)
}

func mapPgError(err error, op, conflictMsg, fkMsg string, fkIsConflict bool) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case pgCodeUniqueViolation:
			if conflictMsg == "" {
				conflictMsg = "запись с такими данными уже существует"
			}
			return apperror.Conflict(conflictMsg)
		case pgCodeForeignKeyViolation:
			if fkMsg == "" {
				fkMsg = "связанная запись не найдена"
			}
			if fkIsConflict {
				return apperror.Conflict(fkMsg)
			}
			return apperror.InvalidInput(fkMsg)
		case pgCodeCheckViolation:
			return apperror.InvalidInput("данные нарушают ограничения целостности")
		case pgCodeInvalidTextRepr:
			return apperror.InvalidInput("некорректный формат значения")
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}

func toNullFloat64(value *float64) sql.NullFloat64 {
	if value == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *value, Valid: true}
}

func fromNullFloat64(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	v := value.Float64
	return &v
}
