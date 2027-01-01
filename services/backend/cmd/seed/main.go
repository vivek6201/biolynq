package main

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/config"
	"github.com/vivek6201/biolynq/internal/db"
	"github.com/vivek6201/biolynq/internal/models"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	gdb, err := db.Connect(ctx, cfg)
	if err != nil {
		slog.Error("failed to connect postgres", "error", err)
		os.Exit(1)
	}
	defer func() { _ = db.Close(gdb) }()

	if err := seedPlansAndFeatures(ctx, gdb); err != nil {
		slog.Error("failed to seed plans and features", "error", err)
		os.Exit(1)
	}

	isProd := os.Getenv("ENV") == "production"
	email := os.Getenv("SEED_ADMIN_EMAIL")
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	name := envOrDefault("SEED_ADMIN_NAME", "Super Admin")

	if isProd {
		if email == "" || password == "" {
			slog.Error("SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD must be set when ENV=production")
			os.Exit(1)
		}
		if password == "admin123456" || len(password) < 12 {
			slog.Error("SEED_ADMIN_PASSWORD must be at least 12 characters and cannot be the default password in production")
			os.Exit(1)
		}
	} else {
		if email == "" {
			email = "admin@biolynq.app"
		}
		if password == "" {
			password = "admin123456"
		}
	}

	var existing models.Admin
	err = gdb.WithContext(ctx).Where("LOWER(email) = LOWER(?)", email).First(&existing).Error
	if err == nil {
		slog.Info("super_admin already exists", "email", existing.Email, "id", existing.ID)
		return
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		slog.Error("failed to query admins", "error", err)
		os.Exit(1)
	}

	hash, err := authsvc.HashPassword(password)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		os.Exit(1)
	}

	admin := models.Admin{
		Email:        email,
		Name:         name,
		PasswordHash: hash,
		Role:         models.AdminRoleSuperAdmin,
		Status:       models.AdminStatusActive,
	}
	if err := gdb.WithContext(ctx).Create(&admin).Error; err != nil {
		slog.Error("failed to create super_admin", "error", err)
		os.Exit(1)
	}

	slog.Info("created super_admin", "email", admin.Email, "role", admin.Role, "id", admin.ID)
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
