package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration for the API and worker processes.
type Config struct {
	Port            string
	DatabaseURL     string
	RedisURL        string
	SessionSecret   string
	AllowOrigins    string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLife     time.Duration
	DBConnMaxIdle     time.Duration
	S3Endpoint        string
	S3PresignEndpoint string
	S3Region          string
	S3Bucket          string
	S3AccessKeyID     string
	S3SecretAccessKey string
	S3PublicBaseURL   string
	S3UsePathStyle    bool
	EmailProvider        string
	ResendAPIKey         string
	EmailFrom            string
	AppURL               string
	OAuthRedirectBaseURL string
	GoogleClientID           string
	GoogleClientSecret       string
	GeoIPMMDBPath            string
	PaymentProvider          string
	RazorpayKeyID            string
	RazorpayKeySecret        string
	RazorpayWebhookSecret    string
	PaymentMockWebhookSecret string
}

// Load reads configuration from .env (if present) and environment variables.
func Load() (*Config, error) {
	// Load .env from CWD or monorepo root when running locally; ignore if absent (e.g. Docker/prod).
	for _, path := range []string{".env", "../../.env"} {
		if err := godotenv.Load(path); err == nil {
			break
		}
	}

	cfg := &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		RedisURL:       getEnv("REDIS_URL", "redis://localhost:6379/0"),
		SessionSecret:  os.Getenv("SESSION_SECRET"),
		AllowOrigins:   getEnv("ALLOW_ORIGINS", "http://localhost:3000,http://localhost:3001"),
		DBMaxOpenConns: getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns: getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLife:     getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		DBConnMaxIdle:     getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
		S3Endpoint:        os.Getenv("S3_ENDPOINT"),
		S3PresignEndpoint: os.Getenv("S3_PRESIGN_ENDPOINT"),
		S3Region:          getEnv("S3_REGION", "auto"),
		S3Bucket:          os.Getenv("S3_BUCKET"),
		S3AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
		S3SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		S3PublicBaseURL:   os.Getenv("S3_PUBLIC_BASE_URL"),
		S3UsePathStyle:    getEnvBool("S3_USE_PATH_STYLE", true),
		EmailProvider:        os.Getenv("EMAIL_PROVIDER"),
		ResendAPIKey:         os.Getenv("RESEND_API_KEY"),
		EmailFrom:            getEnv("EMAIL_FROM", "BioLynq <no-reply@biolynq.in>"),
		AppURL:               getEnv("APP_URL", "http://localhost:3000"),
		OAuthRedirectBaseURL: getEnv("OAUTH_REDIRECT_BASE_URL", "http://localhost:8080"),
		GoogleClientID:           os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:       os.Getenv("GOOGLE_CLIENT_SECRET"),
		GeoIPMMDBPath:            os.Getenv("GEOIP_MMDB_PATH"),
		PaymentProvider:          strings.ToLower(strings.TrimSpace(os.Getenv("PAYMENT_PROVIDER"))),
		RazorpayKeyID:            os.Getenv("RAZORPAY_KEY_ID"),
		RazorpayKeySecret:        os.Getenv("RAZORPAY_KEY_SECRET"),
		RazorpayWebhookSecret:    os.Getenv("RAZORPAY_WEBHOOK_SECRET"),
		PaymentMockWebhookSecret: os.Getenv("PAYMENT_MOCK_WEBHOOK_SECRET"),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.SessionSecret == "" {
		if strings.EqualFold(os.Getenv("ENV"), "production") {
			return nil, fmt.Errorf("SESSION_SECRET is required in production")
		}
		slog.Warn("SESSION_SECRET is not set; cookie signing and daily IP salt fallbacks are active (dev only)")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
