package router

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

// Dependencies groups all inbound HTTP handlers and shared adapters wired by the composition root.
type Dependencies struct {
	Health        *handler.HealthHandler
	Auth          *handler.AuthHandler
	OAuth         *handler.OAuthHandler
	AdminAuth     *handler.AdminAuthHandler
	AdminConsole  *handler.AdminConsoleHandler
	Profile       *handler.ProfileHandler
	Plan          *handler.PlanHandler
	Billing       *handler.BillingHandler
	Link          *handler.LinkHandler
	Redirect      *handler.RedirectHandler
	Analytics     *handler.AnalyticsHandler
	Upload        *handler.UploadHandler
	AuthService   *authsvc.AuthService
	AdminService  *authsvc.AdminAuthService
	CacheClient   *cache.Client
	Cache         *cache.Cache
	AllowOrigins  string
	SessionSecret string
}

// New configures the Fiber app, global middlewares, and combines all module routers.
func New(deps Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:                 "biolynq-api",
		BodyLimit:               1 * 1024 * 1024, // 1 MB
		ReadTimeout:             10 * time.Second,
		WriteTimeout:            10 * time.Second,
		IdleTimeout:             60 * time.Second,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"127.0.0.1", "10.0.0.0/8", "172.16.0.0/12"},
		ProxyHeader:             fiber.HeaderXForwardedFor,
	})

	allowOrigins := deps.AllowOrigins
	if allowOrigins == "" {
		allowOrigins = "http://localhost:3000,http://localhost:3001"
	}

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(middleware.RequestLogger())
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Requested-With,X-Device-ID,X-Device-Name",
		AllowCredentials: true,
	}))
	app.Use(middleware.CSRFOriginCheck(allowOrigins))

	authLimiter := middleware.RateLimit(deps.CacheClient, middleware.RateLimitPolicy{
		Group:         "auth",
		Window:        time.Minute,
		DeviceLimit:   10,
		IPLimit:       30,
		FailClosed:    true,
		SigningSecret: deps.SessionSecret,
	})

	redirectLimiter := middleware.RateLimit(deps.CacheClient, middleware.RateLimitPolicy{
		Group:         "redirect",
		Window:        time.Minute,
		DeviceLimit:   60,
		IPLimit:       300,
		FailClosed:    false,
		SigningSecret: deps.SessionSecret,
	})

	// Combine module routers
	RegisterHealthRoutes(app, deps.Health)
	RegisterRedirectRoutes(app, deps.Redirect, redirectLimiter)

	v1 := app.Group("/v1")
	RegisterAuthRoutes(v1, deps.Auth, deps.AuthService, authLimiter)
	if deps.OAuth != nil {
		oauthGroup := v1.Group("/auth/oauth")
		oauthGroup.Get("/:provider", authLimiter, deps.OAuth.Begin)
		oauthGroup.Get("/:provider/callback", authLimiter, deps.OAuth.Callback)
	}
	RegisterAdminRoutes(v1, deps.AdminAuth, deps.AdminConsole, deps.AdminService, authLimiter)
	RegisterProfileRoutes(v1, deps.Profile, deps.AuthService)
	RegisterPlanRoutes(v1, deps.Plan, deps.AdminService)
	RegisterBillingRoutes(v1, deps.Billing, deps.AuthService, deps.AdminService, authLimiter)
	RegisterLinkRoutes(v1, deps.Link, deps.AuthService)
	RegisterAnalyticsRoutes(v1, deps.Analytics, deps.AuthService, deps.AdminService)
	RegisterUploadRoutes(v1, deps.Upload, deps.AuthService)

	return app
}
