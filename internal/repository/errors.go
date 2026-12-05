package repository

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrSqidsConfigNotSet = errors.New("sqids config not set")
	ErrDuplicateValue    = errors.New("duplicate value")

	ErrCacheMiss = errors.New("cache not found")
	ErrCacheTypeAssertionMissmatch = errors.New("cache type assertion missmatch")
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