package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	stdhtml "html"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/email"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/models"
	adminrepo "github.com/vivek6201/biolynq/internal/repository/admin"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/shared"
)

// PaginatedResult wraps a paginated list response for the admin console.
type PaginatedResult[T any] struct {
	Items []T   `json:"items"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// UpdateUserStatusInput holds the payload for suspending or reactivating a user.
type UpdateUserStatusInput struct {
	Status string `json:"status" validate:"required,oneof=active suspended"`
	Reason string `json:"reason" validate:"omitempty,max=300"`
}

// UpdateLinkStatusInput holds the payload for enabling or disabling a link.
type UpdateLinkStatusInput struct {
	IsActive bool   `json:"is_active"`
	Reason   string `json:"reason" validate:"omitempty,max=300"`
}

// CreateAdminInput holds the payload to create a new admin account.
type CreateAdminInput struct {
	Email    string `json:"email" validate:"required,email,max=255"`
	Name     string `json:"name" validate:"required,min=2,max=120"`
	Password string `json:"password" validate:"required,min=8,max=128"`
	Role     string `json:"role" validate:"required,oneof=viewer moderator admin super_admin"`
}

// UpdateAdminInput holds optional fields to update an admin's role or status.
type UpdateAdminInput struct {
	Name   *string `json:"name" validate:"omitempty,min=2,max=120"`
	Role   *string `json:"role" validate:"omitempty,oneof=viewer moderator admin super_admin"`
	Status *string `json:"status" validate:"omitempty,oneof=active suspended"`
}

// ConsoleService implements privileged moderation and auditing workflows.
type ConsoleService struct {
	repo          adminrepo.ConsoleRepository
	sessions      authrepo.SessionRepository
	adminSessions authrepo.AdminSessionRepository
	cache         cache.Store
	keys          cache.Keys
	auditPub      stream.AuditPublisher
	emailSender   email.Sender
}

// WithAuditPublisher enables asynchronous audit log publishing via Redis Streams.
func (s *ConsoleService) WithAuditPublisher(pub stream.AuditPublisher) *ConsoleService {
	s.auditPub = pub
	return s
}

// WithEmailSender enables transactional notifications (e.g. account suspension emails).
func (s *ConsoleService) WithEmailSender(sender email.Sender) *ConsoleService {
	s.emailSender = sender
	return s
}

// NewConsoleService constructs a ConsoleService.
func NewConsoleService(
	repo adminrepo.ConsoleRepository,
	sessions authrepo.SessionRepository,
	adminSessions authrepo.AdminSessionRepository,
	store cache.Store,
) *ConsoleService {
	return &ConsoleService{
		repo:          repo,
		sessions:      sessions,
		adminSessions: adminSessions,
		cache:         store,
	}
}

func clampPagination(page, limit, maxLimit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return page, limit
}

// GetUserDetail returns a creator's full profile, links, and active session count.
func (s *ConsoleService) GetUserDetail(ctx context.Context, userID uuid.UUID) (*adminrepo.AdminUserDetail, error) {
	detail, err := s.repo.GetUserDetail(ctx, userID)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	return detail, nil
}

// ListAdmins returns all internal administrator accounts.
func (s *ConsoleService) ListAdmins(ctx context.Context) ([]models.Admin, error) {
	admins, err := s.repo.ListAdmins(ctx)
	if err != nil {
		return nil, err
	}
	if admins == nil {
		admins = []models.Admin{}
	}
	return admins, nil
}

// CreateAdmin creates a new administrator account with the requested role.
func (s *ConsoleService) CreateAdmin(
	ctx context.Context,
	actor *authsvc.AdminPrincipal,
	ip string,
	in CreateAdminInput,
) (*models.Admin, error) {
	emailAddr := strings.ToLower(strings.TrimSpace(in.Email))
	hash, err := authsvc.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	admin := &models.Admin{
		Email:              emailAddr,
		Name:               strings.TrimSpace(in.Name),
		PasswordHash:       hash,
		MustChangePassword: true,
		Role:               models.AdminRole(in.Role),
		Status:             models.AdminStatusActive,
	}
	if err := s.repo.CreateAdmin(ctx, admin); err != nil {
		return nil, err
	}
	s.recordAudit(ctx, actor, ip, "admin.create", "admin", admin.ID.String(), map[string]any{
		"email": admin.Email,
		"role":  admin.Role,
	})
	return admin, nil
}

// UpdateAdmin updates another admin's name, role, or status.
// Suspending an admin immediately revokes all of their active admin sessions.
func (s *ConsoleService) UpdateAdmin(
	ctx context.Context,
	actor *authsvc.AdminPrincipal,
	ip string,
	targetID uuid.UUID,
	in UpdateAdminInput,
) (*models.Admin, error) {
	if actor.AdminID == targetID {
		if in.Status != nil && *in.Status == string(models.AdminStatusSuspended) {
			return nil, shared.ErrInvalidInput
		}
		if in.Role != nil && *in.Role != string(models.AdminRoleSuperAdmin) {
			return nil, shared.ErrInvalidInput
		}
	}

	updates := map[string]any{}
	if in.Name != nil {
		updates["name"] = strings.TrimSpace(*in.Name)
	}
	if in.Role != nil {
		updates["role"] = models.AdminRole(*in.Role)
	}
	if in.Status != nil {
		updates["status"] = models.AdminStatus(*in.Status)
	}

	updated, err := s.repo.UpdateAdmin(ctx, targetID, updates)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}

	if in.Status != nil && *in.Status == string(models.AdminStatusSuspended) && s.adminSessions != nil {
		if hashes, err := s.adminSessions.RevokeAllByAdmin(ctx, targetID, time.Now().UTC()); err == nil && s.cache != nil && len(hashes) > 0 {
			keys := make([]string, 0, len(hashes))
			for _, h := range hashes {
				keys = append(keys, s.keys.Build("sess", "admin", h))
			}
			_ = s.cache.Delete(ctx, keys...)
		}
	}

	s.recordAudit(ctx, actor, ip, "admin.update", "admin", targetID.String(), updates)
	return updated, nil
}

// ListUsers returns a paginated list of platform creators.
func (s *ConsoleService) ListUsers(ctx context.Context, f adminrepo.ListUsersFilter) (*PaginatedResult[adminrepo.AdminUserRow], error) {
	f.Page, f.Limit = clampPagination(f.Page, f.Limit, 100)
	items, total, err := s.repo.ListUsers(ctx, f)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []adminrepo.AdminUserRow{}
	}
	return &PaginatedResult[adminrepo.AdminUserRow]{
		Items: items,
		Page:  f.Page,
		Limit: f.Limit,
		Total: total,
	}, nil
}

// SetUserStatus suspends or reactivates a creator account.
// Suspending a user immediately revokes all active sessions in Postgres and Redis.
func (s *ConsoleService) SetUserStatus(
	ctx context.Context,
	actor *authsvc.AdminPrincipal,
	ip string,
	userID uuid.UUID,
	in UpdateUserStatusInput,
) error {
	status := models.UserStatus(in.Status)
	if status != models.UserStatusActive && status != models.UserStatusSuspended {
		return shared.ErrInvalidInput
	}

	reason := strings.TrimSpace(in.Reason)
	if status == models.UserStatusActive {
		reason = ""
	}
	if err := s.repo.UpdateUserStatus(ctx, userID, status, reason); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return shared.ErrNotFound
		}
		return err
	}

	revokedCount := 0
	if status == models.UserStatusSuspended && s.sessions != nil {
		hashes, err := s.sessions.RevokeAllByUser(ctx, userID, time.Now().UTC())
		if err != nil {
			slog.Error("admin suspend: failed to revoke user sessions", "user_id", userID, "error", err)
		} else {
			revokedCount = len(hashes)
			if s.cache != nil && len(hashes) > 0 {
				keys := make([]string, 0, len(hashes))
				for _, h := range hashes {
					keys = append(keys, s.keys.Build("sess", "user", h))
				}
				_ = s.cache.Delete(ctx, keys...)
			}
		}
	}

	// Purge cached public bio page and link redirect keys immediately on suspend/reactivate.
	if s.cache != nil {
		if detail, err := s.repo.GetUserDetail(ctx, userID); err == nil && detail != nil {
			keys := make([]string, 0, 1+len(detail.BioLinks)+len(detail.ShortLinks))
			if detail.User.Username != "" {
				keys = append(keys, s.keys.Build("pub", "profile", strings.ToLower(detail.User.Username)))
			}
			for _, bl := range detail.BioLinks {
				keys = append(keys, s.keys.Build("redirect", "bio", bl.ID.String()))
			}
			for _, sl := range detail.ShortLinks {
				keys = append(keys, s.keys.Build("redirect", "short", strings.ToLower(sl.Code)))
			}
			if len(keys) > 0 {
				_ = s.cache.Delete(ctx, keys...)
			}
		}
	}

	action := "user.reactivate"
	if status == models.UserStatusSuspended {
		action = "user.suspend"
		if s.emailSender != nil {
			if detail, err := s.repo.GetUserDetail(ctx, userID); err == nil && detail != nil && detail.User.Email != "" {
				reasonText := strings.TrimSpace(in.Reason)
				if reasonText == "" {
					reasonText = "Violation of BioLynq's Terms of Service or Acceptable Use Policy."
				}
				subject := "Your BioLynq account has been suspended"
				text := fmt.Sprintf(
					"Hi,\n\nYour BioLynq account has been suspended and all active sessions have been signed out.\n\nReason: %s\n\nIf you believe this was a mistake, contact support@biolynq.in.",
					reasonText,
				)
				html := fmt.Sprintf(
					"<p>Hi,</p><p>Your <strong>BioLynq</strong> account has been suspended and all active sessions have been signed out.</p><p><strong>Reason:</strong> %s</p><p>If you believe this was a mistake, please contact <a href=\"mailto:support@biolynq.in\">support@biolynq.in</a>.</p>",
					stdhtml.EscapeString(reasonText),
				)
				if err := s.emailSender.Send(ctx, email.Message{
					From:    email.FromNoReply,
					To:      detail.User.Email,
					Subject: subject,
					HTML:    html,
					Text:    text,
				}); err != nil {
					slog.Warn("admin suspend: failed to enqueue suspension email", "user_id", userID, "error", err)
				}
			}
		}
	}
	s.recordAudit(ctx, actor, ip, action, "user", userID.String(), map[string]any{
		"status":           status,
		"reason":           strings.TrimSpace(in.Reason),
		"revoked_sessions": revokedCount,
	})
	return nil
}

// ListLinks returns a paginated moderation view across bio links and short links.
func (s *ConsoleService) ListLinks(ctx context.Context, f adminrepo.ListLinksFilter) (*PaginatedResult[adminrepo.AdminLinkRow], error) {
	f.Page, f.Limit = clampPagination(f.Page, f.Limit, 100)
	items, total, err := s.repo.ListLinks(ctx, f)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []adminrepo.AdminLinkRow{}
	}
	return &PaginatedResult[adminrepo.AdminLinkRow]{
		Items: items,
		Page:  f.Page,
		Limit: f.Limit,
		Total: total,
	}, nil
}

// SetLinkActive enables or disables a bio link or short link and invalidates related caches.
func (s *ConsoleService) SetLinkActive(
	ctx context.Context,
	actor *authsvc.AdminPrincipal,
	ip string,
	linkType string,
	linkID uuid.UUID,
	in UpdateLinkStatusInput,
) error {
	switch linkType {
	case "bio_link":
		_, username, err := s.repo.SetBioLinkActive(ctx, linkID, in.IsActive)
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return shared.ErrNotFound
			}
			return err
		}
		if s.cache != nil {
			_ = s.cache.Delete(ctx, s.keys.Build("redirect", "bio", linkID.String()))
			if username != "" {
				_ = s.cache.Delete(ctx, s.keys.Build("pub", "profile", strings.ToLower(username)))
			}
		}
	case "short_link":
		link, err := s.repo.SetShortLinkActive(ctx, linkID, in.IsActive)
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return shared.ErrNotFound
			}
			return err
		}
		if s.cache != nil && link.Code != "" {
			_ = s.cache.Delete(ctx, s.keys.Build("redirect", "short", strings.ToLower(link.Code)))
		}
	default:
		return shared.ErrInvalidInput
	}

	action := "link.disable"
	if in.IsActive {
		action = "link.enable"
	}
	s.recordAudit(ctx, actor, ip, action, linkType, linkID.String(), map[string]any{
		"is_active": in.IsActive,
		"reason":    strings.TrimSpace(in.Reason),
	})
	return nil
}

// ListAuditLogs returns paginated admin audit log entries.
func (s *ConsoleService) ListAuditLogs(ctx context.Context, f adminrepo.ListAuditLogsFilter) (*PaginatedResult[models.AdminAuditLog], error) {
	f.Page, f.Limit = clampPagination(f.Page, f.Limit, 100)
	items, total, err := s.repo.ListAuditLogs(ctx, f)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.AdminAuditLog{}
	}
	return &PaginatedResult[models.AdminAuditLog]{
		Items: items,
		Page:  f.Page,
		Limit: f.Limit,
		Total: total,
	}, nil
}

func (s *ConsoleService) recordAudit(
	ctx context.Context,
	actor *authsvc.AdminPrincipal,
	ip string,
	action string,
	targetType string,
	targetID string,
	meta map[string]any,
) {
	raw, _ := json.Marshal(meta)
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	now := time.Now().UTC()

	if s.auditPub != nil {
		err := s.auditPub.PublishAuditJob(ctx, stream.AuditJob{
			AdminID:    actor.AdminID,
			AdminEmail: actor.Email,
			Action:     action,
			TargetType: targetType,
			TargetID:   targetID,
			Metadata:   raw,
			IPAddress:  ip,
			CreatedAt:  now,
		})
		if err != nil {
			slog.Error("failed to enqueue async admin audit log", "action", action, "target_id", targetID, "error", err)
		}
		return
	}

	entry := &models.AdminAuditLog{
		AdminID:    actor.AdminID,
		AdminEmail: actor.Email,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Metadata:   raw,
		IPAddress:  ip,
		CreatedAt:  now,
	}
	if err := s.repo.CreateAuditLog(ctx, entry); err != nil {
		slog.Error("failed to record admin audit log", "action", action, "target_id", targetID, "error", err)
	}
}
