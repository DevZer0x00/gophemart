package helper

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

// IsDuplicateError сверяет является ли переданная ошибка дублированием уникального ключа
func IsDuplicateError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == pgerrcode.UniqueViolation
	}
	return false
}

// IsNoRows возвращает true, если переданная ошибка является ошибкой об отсутствии row
func IsNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
