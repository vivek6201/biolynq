package shared_test

import (
	"testing"

	"github.com/vivek6201/biolynq/internal/shared"
)

func TestSentinelErrorsAreDistinctAndNonEmpty(t *testing.T) {
	errs := []error{
		shared.ErrInvalidInput,
		shared.ErrNotFound,
		shared.ErrUnauthenticated,
		shared.ErrInvalidCredentials,
		shared.ErrAccountSuspended,
		shared.ErrUsernameNotAvailable,
		shared.ErrEmailOrUsernameTaken,
		shared.ErrProfileNotFound,
		shared.ErrBioLinkNotFound,
		shared.ErrShortLinkNotFound,
		shared.ErrAliasNotAvailable,
		shared.ErrRedirectNotFound,
	}

	seen := make(map[string]struct{}, len(errs))
	for _, err := range errs {
		if err == nil || err.Error() == "" {
			t.Fatalf("sentinel error must be non-nil and non-empty")
		}
		msg := err.Error()
		if _, dup := seen[msg]; dup {
			t.Fatalf("duplicate sentinel error message: %q", msg)
		}
		seen[msg] = struct{}{}
	}
}
