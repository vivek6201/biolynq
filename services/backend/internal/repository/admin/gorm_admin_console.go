package admin

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

// ListUsersFilter controls pagination and filtering for admin user listings.
type ListUsersFilter struct {
	Page   int
	Limit  int
	Query  string
	Status string
}

// AdminUserRow is a flattened creator summary returned in the admin user list.
type AdminUserRow struct {
	ID              uuid.UUID         `json:"id"`
	Email           string            `json:"email"`
	Status          models.UserStatus `json:"status"`
	StatusReason    string            `json:"status_reason,omitempty"`
	Plan            string            `json:"plan"`
	PlanExpiresAt   *time.Time        `json:"plan_expires_at"`
	EmailVerifiedAt *time.Time        `json:"email_verified_at"`
	Username        string            `json:"username"`
	DisplayName     string            `json:"display_name"`
	BioLinkCount    int64             `json:"bio_link_count"`
	ShortLinkCount  int64             `json:"short_link_count"`
	CreatedAt       time.Time         `json:"created_at"`
}

// ListLinksFilter controls pagination and filtering for admin link moderation.
type ListLinksFilter struct {
	Page   int
	Limit  int
	Type   string // "all", "bio_link", "short_link"
	Status string // "all", "active", "disabled"
	Query  string
}

// AdminLinkRow represents either a bio link or a short link for moderation.
type AdminLinkRow struct {
	ID            uuid.UUID `json:"id"`
	LinkType      string    `json:"link_type"`
	Title         string    `json:"title"`
	Code          string    `json:"code"`
	URL           string    `json:"url"`
	IsActive      bool      `json:"is_active"`
	ClickCount    int64     `json:"click_count"`
	OwnerUserID   uuid.UUID `json:"owner_user_id"`
	OwnerUsername string    `json:"owner_username"`
	OwnerEmail    string    `json:"owner_email"`
	CreatedAt     time.Time `json:"created_at"`
}

// ListAuditLogsFilter controls pagination and filtering for admin audit logs.
type ListAuditLogsFilter struct {
	Page       int
	Limit      int
	Action     string
	TargetType string
}

// AdminUserDetail contains the full moderation snapshot for a single creator.
type AdminUserDetail struct {
	User           AdminUserRow       `json:"user"`
	Bio            string             `json:"bio"`
	AvatarURL      string             `json:"avatar_url"`
	IsPublished    bool               `json:"is_published"`
	ActiveSessions int64              `json:"active_sessions"`
	BioLinks       []models.BioLink   `json:"bio_links"`
	ShortLinks     []models.ShortLink `json:"short_links"`
}

// ConsoleRepository defines persistence operations for the admin console.
type ConsoleRepository interface {
	ListUsers(ctx context.Context, f ListUsersFilter) ([]AdminUserRow, int64, error)
	GetUserDetail(ctx context.Context, userID uuid.UUID) (*AdminUserDetail, error)
	UpdateUserStatus(ctx context.Context, userID uuid.UUID, status models.UserStatus, reason string) error
	ListLinks(ctx context.Context, f ListLinksFilter) ([]AdminLinkRow, int64, error)
	SetBioLinkActive(ctx context.Context, id uuid.UUID, active bool) (*models.BioLink, string, error)
	SetShortLinkActive(ctx context.Context, id uuid.UUID, active bool) (*models.ShortLink, error)
	ListAdmins(ctx context.Context) ([]models.Admin, error)
	CreateAdmin(ctx context.Context, admin *models.Admin) error
	UpdateAdmin(ctx context.Context, id uuid.UUID, updates map[string]any) (*models.Admin, error)
	CreateAuditLog(ctx context.Context, entry *models.AdminAuditLog) error
	ListAuditLogs(ctx context.Context, f ListAuditLogsFilter) ([]models.AdminAuditLog, int64, error)
}

type gormConsoleRepo struct {
	db *gorm.DB
}

// NewConsoleRepository returns a GORM-backed ConsoleRepository.
func NewConsoleRepository(db *gorm.DB) ConsoleRepository {
	return &gormConsoleRepo{db: db}
}

func (r *gormConsoleRepo) ListUsers(ctx context.Context, f ListUsersFilter) ([]AdminUserRow, int64, error) {
	base := r.db.WithContext(ctx).
		Table("users u").
		Joins("LEFT JOIN profiles p ON p.user_id = u.id AND p.deleted_at IS NULL").
		Where("u.deleted_at IS NULL")

	if f.Status == string(models.UserStatusActive) || f.Status == string(models.UserStatusSuspended) {
		base = base.Where("u.status = ?", f.Status)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		base = base.Where("(LOWER(u.email) LIKE ? OR LOWER(COALESCE(p.username, '')) LIKE ? OR LOWER(COALESCE(p.display_name, '')) LIKE ?)", like, like, like)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.Limit
	var rows []AdminUserRow
	err := base.
		Select(`u.id, u.email, u.status, COALESCE(u.status_reason, '') AS status_reason, u.plan, u.plan_expires_at, u.email_verified_at,
			COALESCE(p.username, '') AS username,
			COALESCE(p.display_name, '') AS display_name,
			(SELECT COUNT(*) FROM bio_links bl WHERE bl.profile_id = p.id AND bl.deleted_at IS NULL) AS bio_link_count,
			(SELECT COUNT(*) FROM short_links sl WHERE sl.user_id = u.id AND sl.deleted_at IS NULL) AS short_link_count,
			u.created_at`).
		Order("u.created_at DESC").
		Limit(f.Limit).
		Offset(offset).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *gormConsoleRepo) GetUserDetail(ctx context.Context, userID uuid.UUID) (*AdminUserDetail, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("Profile").
		Where("id = ? AND deleted_at IS NULL", userID).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var activeSessions int64
	_ = r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", userID, time.Now().UTC()).
		Count(&activeSessions).Error

	bioLinks := []models.BioLink{}
	var username, displayName, bio, avatarURL string
	var isPublished bool
	if user.Profile != nil {
		username = user.Profile.Username
		displayName = user.Profile.DisplayName
		bio = user.Profile.Bio
		avatarURL = user.Profile.AvatarURL
		isPublished = user.Profile.IsPublished
		_ = r.db.WithContext(ctx).
			Where("profile_id = ? AND deleted_at IS NULL", user.Profile.ID).
			Order("position ASC, created_at DESC").
			Find(&bioLinks).Error
	}

	shortLinks := []models.ShortLink{}
	_ = r.db.WithContext(ctx).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Order("created_at DESC").
		Find(&shortLinks).Error

	return &AdminUserDetail{
		User: AdminUserRow{
			ID:              user.ID,
			Email:           user.Email,
			Status:          user.Status,
			StatusReason:    user.StatusReason,
			Plan:            user.Plan,
			PlanExpiresAt:   user.PlanExpiresAt,
			EmailVerifiedAt: user.EmailVerifiedAt,
			Username:        username,
			DisplayName:     displayName,
			BioLinkCount:    int64(len(bioLinks)),
			ShortLinkCount:  int64(len(shortLinks)),
			CreatedAt:       user.CreatedAt,
		},
		Bio:            bio,
		AvatarURL:      avatarURL,
		IsPublished:    isPublished,
		ActiveSessions: activeSessions,
		BioLinks:       bioLinks,
		ShortLinks:     shortLinks,
	}, nil
}

func (r *gormConsoleRepo) ListAdmins(ctx context.Context) ([]models.Admin, error) {
	var admins []models.Admin
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		Find(&admins).Error
	return admins, err
}

func (r *gormConsoleRepo) CreateAdmin(ctx context.Context, admin *models.Admin) error {
	return r.db.WithContext(ctx).Create(admin).Error
}

func (r *gormConsoleRepo) UpdateAdmin(ctx context.Context, id uuid.UUID, updates map[string]any) (*models.Admin, error) {
	var admin models.Admin
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&admin).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, dberr.ErrNotFound
		}
		return nil, err
	}
	if len(updates) > 0 {
		if err := r.db.WithContext(ctx).Model(&admin).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&admin).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *gormConsoleRepo) UpdateUserStatus(ctx context.Context, userID uuid.UUID, status models.UserStatus, reason string) error {
	var storedReason *string
	if trimmed := strings.TrimSpace(reason); trimmed != "" {
		storedReason = &trimmed
	}
	res := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ? AND deleted_at IS NULL", userID).
		Updates(map[string]any{
			"status":        status,
			"status_reason": storedReason,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return dberr.ErrNotFound
	}
	return nil
}

func (r *gormConsoleRepo) ListLinks(ctx context.Context, f ListLinksFilter) ([]AdminLinkRow, int64, error) {
	unionSQL := `
		SELECT
			bl.id,
			'bio_link' AS link_type,
			bl.title,
			COALESCE(sl.code, '') AS code,
			bl.url,
			bl.is_active,
			bl.click_count,
			u.id AS owner_user_id,
			COALESCE(p.username, '') AS owner_username,
			u.email AS owner_email,
			bl.created_at
		FROM bio_links bl
		JOIN profiles p ON p.id = bl.profile_id AND p.deleted_at IS NULL
		JOIN users u ON u.id = p.user_id AND u.deleted_at IS NULL
		LEFT JOIN short_links sl ON sl.id = bl.short_link_id AND sl.deleted_at IS NULL
		WHERE bl.deleted_at IS NULL
		UNION ALL
		SELECT
			sl.id,
			'short_link' AS link_type,
			'' AS title,
			sl.code,
			sl.target_url AS url,
			sl.is_active,
			sl.click_count,
			u.id AS owner_user_id,
			COALESCE(p.username, '') AS owner_username,
			u.email AS owner_email,
			sl.created_at
		FROM short_links sl
		JOIN users u ON u.id = sl.user_id AND u.deleted_at IS NULL
		LEFT JOIN profiles p ON p.user_id = u.id AND p.deleted_at IS NULL
		WHERE sl.deleted_at IS NULL
	`

	base := r.db.WithContext(ctx).Table("(" + unionSQL + ") AS all_links")

	if f.Type == "bio_link" || f.Type == "short_link" {
		base = base.Where("link_type = ?", f.Type)
	}
	if f.Status == "active" {
		base = base.Where("is_active = true")
	} else if f.Status == "disabled" {
		base = base.Where("is_active = false")
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		like := "%" + strings.ToLower(q) + "%"
		base = base.Where("(LOWER(title) LIKE ? OR LOWER(code) LIKE ? OR LOWER(url) LIKE ? OR LOWER(owner_username) LIKE ? OR LOWER(owner_email) LIKE ?)", like, like, like, like, like)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.Limit
	var rows []AdminLinkRow
	err := base.
		Order("click_count DESC, created_at DESC").
		Limit(f.Limit).
		Offset(offset).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *gormConsoleRepo) SetBioLinkActive(ctx context.Context, id uuid.UUID, active bool) (*models.BioLink, string, error) {
	var link models.BioLink
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&link).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", dberr.ErrNotFound
		}
		return nil, "", err
	}
	if err := r.db.WithContext(ctx).Model(&link).Update("is_active", active).Error; err != nil {
		return nil, "", err
	}
	link.IsActive = active

	var username string
	_ = r.db.WithContext(ctx).Table("profiles").Where("id = ?", link.ProfileID).Pluck("username", &username).Error
	return &link, username, nil
}

func (r *gormConsoleRepo) SetShortLinkActive(ctx context.Context, id uuid.UUID, active bool) (*models.ShortLink, error) {
	var link models.ShortLink
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&link).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, dberr.ErrNotFound
		}
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&link).Update("is_active", active).Error; err != nil {
		return nil, err
	}
	link.IsActive = active
	return &link, nil
}

func (r *gormConsoleRepo) CreateAuditLog(ctx context.Context, entry *models.AdminAuditLog) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *gormConsoleRepo) ListAuditLogs(ctx context.Context, f ListAuditLogsFilter) ([]models.AdminAuditLog, int64, error) {
	base := r.db.WithContext(ctx).Model(&models.AdminAuditLog{})
	if a := strings.TrimSpace(f.Action); a != "" {
		base = base.Where("action = ?", a)
	}
	if t := strings.TrimSpace(f.TargetType); t != "" {
		base = base.Where("target_type = ?", t)
	}

	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (f.Page - 1) * f.Limit
	var logs []models.AdminAuditLog
	err := base.Order("created_at DESC").Limit(f.Limit).Offset(offset).Find(&logs).Error
	if err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}
