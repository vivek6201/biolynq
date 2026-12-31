package repository_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

func TestMapPGError(t *testing.T) {
	if err := dberr.MapPGError(nil); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	// Unique violation PgError
	uniqueErr := &pgconn.PgError{Code: "23505", Message: "unique constraint"}
	if got := dberr.MapPGError(uniqueErr); !errors.Is(got, dberr.ErrConflict) {
		t.Fatalf("expected ErrConflict for 23505, got %v", got)
	}

	// Wrapped PgError
	wrapped := fmt.Errorf("insert user: %w", uniqueErr)
	if got := dberr.MapPGError(wrapped); !errors.Is(got, dberr.ErrConflict) {
		t.Fatalf("expected ErrConflict for wrapped 23505, got %v", got)
	}

	// Duplicate key fallback string
	dupMsgErr := errors.New("ERROR: Duplicate Key value violates unique constraint")
	if got := dberr.MapPGError(dupMsgErr); !errors.Is(got, dberr.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate key message, got %v", got)
	}

	// Non-unique PgError passes through
	otherPGErr := &pgconn.PgError{Code: "22P02", Message: "invalid input syntax"}
	if got := dberr.MapPGError(otherPGErr); !errors.Is(got, otherPGErr) {
		t.Fatalf("expected original error, got %v", got)
	}

	// Generic error passes through
	genericErr := errors.New("connection reset")
	if got := dberr.MapPGError(genericErr); !errors.Is(got, genericErr) {
		t.Fatalf("expected generic error passthrough, got %v", got)
	}
}
