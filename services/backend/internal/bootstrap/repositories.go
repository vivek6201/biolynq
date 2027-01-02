package bootstrap

import (
	"gorm.io/gorm"

	adminrepo "github.com/vivek6201/biolynq/internal/repository/admin"
	analyticsrepo "github.com/vivek6201/biolynq/internal/repository/analytics"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	couponrepo "github.com/vivek6201/biolynq/internal/repository/coupon"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	paymentrepo "github.com/vivek6201/biolynq/internal/repository/payment"
	planrepo "github.com/vivek6201/biolynq/internal/repository/plan"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
)

// Repositories groups all GORM-backed persistence adapters.
type Repositories struct {
	User         authrepo.UserRepository
	Session      authrepo.SessionRepository
	OAuthAccount authrepo.OAuthAccountRepository
	Profile      profilerepo.Repository
	BioLink      linkrepo.BioLinkRepository
	ShortLink    linkrepo.ShortLinkRepository
	Admin        authrepo.AdminRepository
	AdminSession authrepo.AdminSessionRepository
	AdminConsole adminrepo.ConsoleRepository
	Analytics    analyticsrepo.Repository
	Plan         planrepo.Repository
	Payment      paymentrepo.Repository
	Coupon       couponrepo.Repository
}

func newRepositories(gdb *gorm.DB) *Repositories {
	return &Repositories{
		User:         authrepo.NewUserRepository(gdb),
		Session:      authrepo.NewSessionRepository(gdb),
		OAuthAccount: authrepo.NewOAuthAccountRepository(gdb),
		Profile:      profilerepo.NewRepository(gdb),
		BioLink:      linkrepo.NewBioLinkRepository(gdb),
		ShortLink:    linkrepo.NewShortLinkRepository(gdb),
		Admin:        authrepo.NewAdminRepository(gdb),
		AdminSession: authrepo.NewAdminSessionRepository(gdb),
		AdminConsole: adminrepo.NewConsoleRepository(gdb),
		Analytics:    analyticsrepo.NewRepository(gdb),
		Plan:         planrepo.NewRepository(gdb),
		Payment:      paymentrepo.NewRepository(gdb),
		Coupon:       couponrepo.NewRepository(gdb),
	}
}
