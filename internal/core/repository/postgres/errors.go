package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	codeUniqueViolation     = "23505"
	codeForeignKeyViolation = "23503"
)

// IsUniqueViolation reports a UNIQUE violation on the given table.
func IsUniqueViolation(err error, table string) bool {
	return isViolation(err, codeUniqueViolation, table)
}

// IsForeignKeyViolation reports a FOREIGN KEY violation on the given table.
func IsForeignKeyViolation(err error, table string) bool {
	return isViolation(err, codeForeignKeyViolation, table)
}

func isViolation(err error, code, table string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code && pgErr.TableName == table
}
