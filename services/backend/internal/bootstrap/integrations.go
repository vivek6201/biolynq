package bootstrap

import (
	"log/slog"

	"github.com/vivek6201/biolynq/internal/adapters/http/handler"
	"github.com/vivek6201/biolynq/internal/adapters/oauth"
	"github.com/vivek6201/biolynq/internal/adapters/storage"
	"github.com/vivek6201/biolynq/internal/config"
)

// newUploadHandler initializes the S3-compatible object storage adapter (RustFS / R2 / S3)
// when configured; otherwise returns nil and disables /v1/uploads/presign.
func newUploadHandler(cfg *config.Config) (*handler.UploadHandler, error) {
	if cfg.S3Endpoint == "" || cfg.S3Bucket == "" || cfg.S3AccessKeyID == "" || cfg.S3SecretAccessKey == "" {
		slog.Warn("object storage env vars not set; /v1/uploads/presign disabled")
		return nil, nil
	}

	objectStore, err := storage.NewS3Store(storage.S3Config{
		Endpoint:        cfg.S3Endpoint,
		PresignEndpoint: cfg.S3PresignEndpoint,
		Region:          cfg.S3Region,
		Bucket:          cfg.S3Bucket,
		AccessKeyID:     cfg.S3AccessKeyID,
		SecretAccessKey: cfg.S3SecretAccessKey,
		PublicBaseURL:   cfg.S3PublicBaseURL,
		UsePathStyle:    cfg.S3UsePathStyle,
	})
	if err != nil {
		return nil, err
	}

	slog.Info("object storage enabled", "bucket", cfg.S3Bucket, "endpoint", cfg.S3Endpoint)
	return handler.NewUploadHandler(objectStore), nil
}

// newOAuthRegistry registers configured external OAuth providers.
func newOAuthRegistry(cfg *config.Config) *oauth.Registry {
	registry := oauth.NewRegistry()
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		redirectBase := cfg.OAuthRedirectBaseURL
		if redirectBase == "" {
			redirectBase = "http://localhost:" + cfg.Port
		}
		redirectURL := redirectBase + "/v1/auth/oauth/google/callback"
		registry.Register(oauth.NewGoogleProvider(oauth.GoogleConfig{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  redirectURL,
		}))
		slog.Info("google oauth enabled", "redirect_url", redirectURL)
	} else {
		slog.Warn("GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET not set; Google OAuth disabled")
	}
	return registry
}
