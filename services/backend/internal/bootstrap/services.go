package bootstrap

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/email"
	"github.com/vivek6201/biolynq/internal/adapters/payment"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/config"
	adminsvc "github.com/vivek6201/biolynq/internal/services/admin"
	analyticssvc "github.com/vivek6201/biolynq/internal/services/analytics"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	billingsvc "github.com/vivek6201/biolynq/internal/services/billing"
	linksvc "github.com/vivek6201/biolynq/internal/services/link"
	plansvc "github.com/vivek6201/biolynq/internal/services/plan"
	profilesvc "github.com/vivek6201/biolynq/internal/services/profile"
	redirectsvc "github.com/vivek6201/biolynq/internal/services/redirect"
	shortenersvc "github.com/vivek6201/biolynq/internal/services/shortener"
	"github.com/vivek6201/biolynq/internal/shared"
)

// Services groups all domain services wired for the API server.
type Services struct {
	Plan         *plansvc.Service
	Auth         *authsvc.AuthService
	AdminAuth    *authsvc.AdminAuthService
	AdminConsole *adminsvc.ConsoleService
	Profile      *profilesvc.ProfileService
	Shortener    *shortenersvc.ShortenerService
	Link         *linksvc.LinkService
	Redirect     *redirectsvc.RedirectService
	Analytics    *analyticssvc.AnalyticsService
	Billing      *billingsvc.Service
	AuditPub     stream.AuditPublisher
}

func newServices(
	cfg *config.Config,
	repos *Repositories,
	cacheStore *cache.Cache,
	streamAdapter *stream.RedisStream,
	paymentRegistry *payment.Registry,
) *Services {
	clickPub := stream.NewTelemetryPublisher(streamAdapter)
	planSvc := plansvc.NewService(repos.Plan, cacheStore)

	authSvc := authsvc.NewAuthService(repos.User, repos.Session, repos.Profile, cacheStore).
		WithOAuthAccounts(repos.OAuthAccount).
		WithPlanResolver(func(ctx context.Context, slug string) (any, error) {
			return planSvc.ResolveEntitlements(ctx, slug)
		})

	auditPub := stream.NewAuditPublisher(streamAdapter)
	adminAuthSvc := authsvc.NewAdminAuthService(repos.Admin, repos.AdminSession, cacheStore)
	adminConsoleSvc := adminsvc.NewConsoleService(repos.AdminConsole, repos.Session, repos.AdminSession, cacheStore).
		WithAuditPublisher(auditPub)
	slog.Info("async audit log publisher enabled", "stream", stream.StreamKey(stream.AuditStreamName))

	entitlementResolver := newEntitlementResolver(repos, planSvc)

	profileSvc := profilesvc.NewProfileService(repos.Profile, cacheStore).
		WithPublicAssetBaseURL(cfg.S3PublicBaseURL).
		WithEntitlements(entitlementResolver)
	shortenerSvc := shortenersvc.NewShortenerService(repos.ShortLink, cacheStore).
		WithEntitlements(entitlementResolver)
	linkSvc := linksvc.NewLinkService(repos.BioLink, repos.Profile, shortenerSvc, cacheStore).
		WithPublicAssetBaseURL(cfg.S3PublicBaseURL)
	redirectSvc := redirectsvc.NewRedirectService(repos.ShortLink, repos.BioLink, cacheStore, clickPub)
	analyticsSvc := analyticssvc.NewAnalyticsService(repos.Analytics, repos.Profile, repos.BioLink, repos.ShortLink, cacheStore).
		WithEntitlements(entitlementResolver)

	// Email adapter: enqueue jobs asynchronously onto Redis Stream bl:v1:stream:emails
	// so API requests return immediately while cmd/worker renders templates & delivers mail.
	emailSender := email.NewAsyncSender(stream.NewEmailPublisher(streamAdapter))
	authSvc.WithEmailSender(emailSender, cfg.AppURL)
	adminConsoleSvc.WithEmailSender(emailSender)
	billingSvc := billingsvc.NewService(repos.Payment, repos.Plan, paymentRegistry, cacheStore).
		WithCoupons(repos.Coupon).
		WithEmailSender(emailSender)
	slog.Info("async email publisher enabled", "stream", stream.StreamKey(stream.EmailStreamName))

	return &Services{
		Plan:         planSvc,
		Auth:         authSvc,
		AdminAuth:    adminAuthSvc,
		AdminConsole: adminConsoleSvc,
		Profile:      profileSvc,
		Shortener:    shortenerSvc,
		Link:         linkSvc,
		Redirect:     redirectSvc,
		Analytics:    analyticsSvc,
		Billing:      billingSvc,
		AuditPub:     auditPub,
	}
}

func newEntitlementResolver(repos *Repositories, planSvc *plansvc.Service) shared.UserEntitlementResolver {
	return func(ctx context.Context, userID uuid.UUID) (*shared.EntitlementsSnapshot, error) {
		u, err := repos.User.FindByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		ent, err := planSvc.ResolveEntitlements(ctx, u.EffectivePlan())
		if err != nil {
			return nil, err
		}
		features := make(map[string]shared.FeatureAccess, len(ent.Features))
		for k, v := range ent.Features {
			features[k] = shared.FeatureAccess{Enabled: v.Enabled, Limit: v.Limit}
		}
		return &shared.EntitlementsSnapshot{Plan: ent.Plan, Features: features}, nil
	}
}
