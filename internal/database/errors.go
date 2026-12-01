package database

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrDuplicateRecord          = errors.New("duplicate record")
	ErrForeignKeyViolation      = errors.New("foreign key violation")
	ErrNotNullViolation         = errors.New("required field is missing")
	ErrCheckConstraintViolation = errors.New("check constraint violation")
	ErrAccountNotFound          = errors.New("account not found")
	ErrInsufficientFunds        = errors.New("insufficient funds")
)

func classifyError(err error) error {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23505":
		return fmt.Errorf("%w: %s", ErrDuplicateRecord, pgErr.ConstraintName)

	case "23503":
		return fmt.Errorf("%w: %s", ErrForeignKeyViolation, pgErr.ConstraintName)

	case "23502":
		return fmt.Errorf("%w: %s", ErrNotNullViolation, pgErr.ColumnName)

	case "23514":
		return fmt.Errorf("%w: %s", ErrCheckConstraintViolation, pgErr.ConstraintName)

	default:
		return err
	}
}
