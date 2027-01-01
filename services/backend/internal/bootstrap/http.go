package bootstrap

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/router"
	"github.com/vivek6201/biolynq/internal/adapters/oauth"
	"github.com/vivek6201/biolynq/internal/config"
)

func newRouter(
	cfg *config.Config,
	gdb *gorm.DB,
	cacheClient *cache.Client,
	cacheStore *cache.Cache,
	svcs *Services,
	uploadHandler *handler.UploadHandler,
	oauthRegistry *oauth.Registry,
) *fiber.App {
	return router.New(router.Dependencies{
		Health:        handler.NewHealthHandler(gdb, cacheClient),
		Auth:          handler.NewAuthHandler(svcs.Auth),
		OAuth:         handler.NewOAuthHandler(oauthRegistry, svcs.Auth, cfg.AppURL),
		AdminAuth:     handler.NewAdminAuthHandler(svcs.AdminAuth),
		AdminConsole:  handler.NewAdminConsoleHandler(svcs.AdminConsole),
		Profile:       handler.NewProfileHandler(svcs.Profile).WithTracker(svcs.Redirect),
		Plan:          handler.NewPlanHandler(svcs.Plan).WithAuditPublisher(svcs.AuditPub),
		Billing:       handler.NewBillingHandler(svcs.Billing).WithAuditPublisher(svcs.AuditPub),
		Link:          handler.NewLinkHandler(svcs.Link, svcs.Shortener),
		Redirect:      handler.NewRedirectHandler(svcs.Redirect),
		Analytics:     handler.NewAnalyticsHandler(svcs.Analytics),
		Upload:        uploadHandler,
		AuthService:   svcs.Auth,
		AdminService:  svcs.AdminAuth,
		CacheClient:   cacheClient,
		Cache:         cacheStore,
		AllowOrigins:  cfg.AllowOrigins,
		SessionSecret: cfg.SessionSecret,
	})
}
