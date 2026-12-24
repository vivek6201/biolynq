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

	email := envOrDefault("SEED_ADMIN_EMAIL", "admin@biolynq.app")
	password := envOrDefault("SEED_ADMIN_PASSWORD", "admin123456")
	name := envOrDefault("SEED_ADMIN_NAME", "Super Admin")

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
