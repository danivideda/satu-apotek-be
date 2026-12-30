package repository

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound            = errors.New("not found")
	ErrSqidsConfigNotSet   = errors.New("sqids config not set")
	ErrDuplicateValue      = errors.New("duplicate value")
	ErrForeignKeyViolation = errors.New("item is still being used by other table(s)")

	ErrCacheMiss                   = errors.New("cache not found")
	ErrCacheTypeAssertionMissmatch = errors.New("cache type assertion missmatch")

	WriteError = func(desc string, err error) error { return fmt.Errorf("%s: %w", desc, err) }
)

func isDuplicateError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return true
		}
	}
	return false
}

func isNotFoundError(err error) bool {
	if errors.Is(err, pgx.ErrNoRows) {
		return true
	}
	return false
}

func isForeignKeyError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23503" {
			return true
		}
	}
	return false
}
