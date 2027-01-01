package shared

import "errors"

// Common domain/service errors shared across all backend modules.
var (
	ErrInvalidInput         = errors.New("invalid input")
	ErrNotFound             = errors.New("not found")
	ErrUnauthenticated      = errors.New("unauthenticated")
	ErrInvalidCredentials   = errors.New("invalid email or password")
	ErrAccountSuspended     = errors.New("account is suspended")
	ErrUsernameNotAvailable = errors.New("username not available")
	ErrEmailOrUsernameTaken = errors.New("email or username is already taken")
	ErrProfileNotFound      = errors.New("profile not found")
	ErrBioLinkNotFound      = errors.New("bio link not found")
	ErrShortLinkNotFound    = errors.New("short link not found")
	ErrAliasNotAvailable    = errors.New("alias is not available")
	ErrRedirectNotFound     = errors.New("redirect target not found")
	ErrPlanFeatureRequired  = errors.New("your current plan does not include this feature")
	ErrPlanLimitReached     = errors.New("you have reached your plan limit")
)
