package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/shared"
)

type fakeAdminRepo struct {
	byID    map[uuid.UUID]*models.Admin
	byEmail map[string]*models.Admin
}

func newFakeAdminRepo() *fakeAdminRepo {
	return &fakeAdminRepo{
		byID:    make(map[uuid.UUID]*models.Admin),
		byEmail: make(map[string]*models.Admin),
	}
}

func (f *fakeAdminRepo) seed(a *models.Admin) {
	cp := *a
	f.byID[a.ID] = &cp
	f.byEmail[strings.ToLower(a.Email)] = &cp
}

func (f *fakeAdminRepo) FindByEmail(_ context.Context, email string) (*models.Admin, error) {
	a, ok := f.byEmail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (f *fakeAdminRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Admin, error) {
	a, ok := f.byID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *a
	return &cp, nil
}

func (f *fakeAdminRepo) UpdateLastLogin(_ context.Context, id uuid.UUID, at time.Time) error {
	if a, ok := f.byID[id]; ok {
		a.LastLoginAt = &at
	}
	return nil
}

func (f *fakeAdminRepo) UpdatePassword(_ context.Context, id uuid.UUID, hash string) error {
	a, ok := f.byID[id]
	if !ok {
		return dberr.ErrNotFound
	}
	a.PasswordHash = hash
	a.MustChangePassword = false
	f.byEmail[strings.ToLower(a.Email)] = a
	return nil
}

type fakeAdminSessionRepo struct {
	byHash map[string]*models.AdminSession
}

func newFakeAdminSessionRepo() *fakeAdminSessionRepo {
	return &fakeAdminSessionRepo{byHash: make(map[string]*models.AdminSession)}
}

func (f *fakeAdminSessionRepo) Create(_ context.Context, s *models.AdminSession) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	cp := *s
	f.byHash[s.TokenHash] = &cp
	return nil
}

func (f *fakeAdminSessionRepo) FindByTokenHash(_ context.Context, hash string) (*models.AdminSession, error) {
	s, ok := f.byHash[hash]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *s
	return &cp, nil
}

func (f *fakeAdminSessionRepo) Touch(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (f *fakeAdminSessionRepo) RevokeByTokenHash(_ context.Context, hash string, at time.Time) error {
	if s, ok := f.byHash[hash]; ok {
		s.Revoked = true
		s.RevokedAt = &at
	}
	return nil
}

func (f *fakeAdminSessionRepo) RevokeAllByAdmin(_ context.Context, adminID uuid.UUID, at time.Time) ([]string, error) {
	var hashes []string
	for h, s := range f.byHash {
		if s.AdminID == adminID && !s.Revoked {
			s.Revoked = true
			s.RevokedAt = &at
			hashes = append(hashes, h)
		}
	}
	return hashes, nil
}

func TestAdminAuthServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	admins := newFakeAdminRepo()
	sessions := newFakeAdminSessionRepo()
	svc := authsvc.NewAdminAuthService(admins, sessions, nil)

	pwHash, err := authsvc.HashPassword("SuperSecret123!")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	adminID := uuid.New()
	admins.seed(&models.Admin{
		ID:           adminID,
		Email:        "admin@biolynq.in",
		Name:         "Vivek",
		PasswordHash: pwHash,
		Role:         models.AdminRoleSuperAdmin,
		Status:       models.AdminStatusActive,
	})

	// Unknown email
	if _, err := svc.Login(ctx, authsvc.LoginInput{Email: "nope@biolynq.in", Password: "SuperSecret123!"}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Wrong password
	if _, err := svc.Login(ctx, authsvc.LoginInput{Email: "admin@biolynq.in", Password: "wrong"}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Successful login
	res, err := svc.Login(ctx, authsvc.LoginInput{Email: "ADMIN@biolynq.in", Password: "SuperSecret123!"}, authsvc.ClientMeta{IPAddress: "1.2.3.4"})
	if err != nil || res.RawToken == "" {
		t.Fatalf("expected login success, res=%+v err=%v", res, err)
	}

	// Authenticate
	principal, err := svc.Authenticate(ctx, res.RawToken)
	if err != nil || principal.AdminID != adminID {
		t.Fatalf("expected valid admin principal, p=%+v err=%v", principal, err)
	}

	// Change password rejects same password
	if err := svc.ChangePassword(ctx, res.RawToken, principal, authsvc.AdminChangePasswordInput{
		CurrentPassword: "SuperSecret123!",
		NewPassword:     "SuperSecret123!",
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for identical password, got %v", err)
	}

	// Change password succeeds
	if err := svc.ChangePassword(ctx, res.RawToken, principal, authsvc.AdminChangePasswordInput{
		CurrentPassword: "SuperSecret123!",
		NewPassword:     "NewSuperSecret456!",
	}); err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}

	// Old password fails, new works
	if _, err := svc.Login(ctx, authsvc.LoginInput{Email: "admin@biolynq.in", Password: "SuperSecret123!"}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrInvalidCredentials) {
		t.Fatalf("expected old password rejected, got %v", err)
	}

	// Logout revokes session
	if err := svc.Logout(ctx, res.RawToken); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if _, err := svc.Authenticate(ctx, res.RawToken); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated after logout, got %v", err)
	}

	// Suspended admin blocked
	suspended := &models.Admin{
		ID:           uuid.New(),
		Email:        "suspended@biolynq.in",
		PasswordHash: pwHash,
		Role:         models.AdminRoleAdmin,
		Status:       models.AdminStatusSuspended,
	}
	admins.seed(suspended)
	if _, err := svc.Login(ctx, authsvc.LoginInput{Email: suspended.Email, Password: "SuperSecret123!"}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrAccountSuspended) {
		t.Fatalf("expected ErrAccountSuspended, got %v", err)
	}
}
