package config_test

import (
	"testing"
	"time"

	"github.com/vivek6201/biolynq/internal/config"
)

func TestConfigLoadDefaultsAndValidation(t *testing.T) {
	// Run inside a temp dir so repo .env is not picked up by godotenv.Load(".env").
	t.Chdir(t.TempDir())

	t.Setenv("DATABASE_URL", "")
	t.Setenv("SESSION_SECRET", "")
	t.Setenv("ENV", "development")

	if _, err := config.Load(); err == nil {
		t.Fatalf("expected error when DATABASE_URL is missing")
	}

	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/biolynq?sslmode=disable")
	t.Setenv("PORT", "")
	t.Setenv("REDIS_URL", "")
	t.Setenv("DB_MAX_OPEN_CONNS", "not-an-int")
	t.Setenv("DB_CONN_MAX_LIFETIME", "not-a-duration")
	t.Setenv("S3_USE_PATH_STYLE", "not-a-bool")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %q", cfg.Port)
	}
	if cfg.DBMaxOpenConns != 25 {
		t.Fatalf("expected default DBMaxOpenConns 25, got %d", cfg.DBMaxOpenConns)
	}
	if cfg.DBConnMaxLife != 30*time.Minute {
		t.Fatalf("expected default DBConnMaxLife 30m, got %v", cfg.DBConnMaxLife)
	}
	if !cfg.S3UsePathStyle {
		t.Fatalf("expected default S3UsePathStyle true")
	}

	// Production requires SESSION_SECRET
	t.Setenv("ENV", "production")
	t.Setenv("SESSION_SECRET", "")
	if _, err := config.Load(); err == nil {
		t.Fatalf("expected error when SESSION_SECRET is missing in production")
	}

	// Production succeeds with explicit overrides
	t.Setenv("SESSION_SECRET", "super-secret-value-at-least-32-chars")
	t.Setenv("PORT", "9090")
	t.Setenv("DB_MAX_OPEN_CONNS", "50")
	t.Setenv("DB_CONN_MAX_LIFETIME", "15m")
	t.Setenv("S3_USE_PATH_STYLE", "false")

	prodCfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error in production: %v", err)
	}
	if prodCfg.Port != "9090" || prodCfg.DBMaxOpenConns != 50 || prodCfg.DBConnMaxLife != 15*time.Minute || prodCfg.S3UsePathStyle {
		t.Fatalf("unexpected overridden config: %+v", prodCfg)
	}
}
