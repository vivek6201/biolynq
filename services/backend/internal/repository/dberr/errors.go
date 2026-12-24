package dberr

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound = errors.New("repository: record not found")
	ErrConflict = errors.New("repository: record already exists")
)

// MapPGError converts PostgreSQL constraint violations into repository sentinel errors.
func MapPGError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrConflict
	}
	if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
		return ErrConflict
	}
	return err
}
