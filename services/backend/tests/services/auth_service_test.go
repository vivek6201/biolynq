package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	profilerepo "github.com/vivek6201/biolynq/internal/repository/profile"
	authsvc "github.com/vivek6201/biolynq/internal/services/auth"
	"github.com/vivek6201/biolynq/internal/shared"
)

type memUserRepo struct {
	byEmail   map[string]*models.User
	byID      map[uuid.UUID]*models.User
	usernames map[string]struct{}
	deletions []*models.AccountDeletionEvent
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{
		byEmail:   make(map[string]*models.User),
		byID:      make(map[uuid.UUID]*models.User),
		usernames: make(map[string]struct{}),
	}
}

func (m *memUserRepo) UpdatePasswordHash(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}

func (m *memUserRepo) MarkEmailVerified(_ context.Context, _ uuid.UUID, _ time.Time) error {
	return nil
}

func (m *memUserRepo) SoftDeleteAccount(_ context.Context, userID uuid.UUID, event *models.AccountDeletionEvent) (*authrepo.SoftDeleteResult, error) {
	u, ok := m.byID[userID]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	res := &authrepo.SoftDeleteResult{}
	if u.Profile != nil {
		res.Username = u.Profile.Username
	}
	if event != nil {
		cp := *event
		m.deletions = append(m.deletions, &cp)
	}
	delete(m.byID, userID)
	delete(m.byEmail, strings.ToLower(u.Email))
	return res, nil
}

func (m *memUserRepo) SuspendUnverifiedBefore(_ context.Context, _, _ time.Time) (*authrepo.SuspendedUnverifiedResult, error) {
	return &authrepo.SuspendedUnverifiedResult{}, nil
}

func (m *memUserRepo) CreateWithProfile(_ context.Context, u *models.User, p *models.Profile) error {
	if _, exists := m.byEmail[u.Email]; exists {
		return dberr.ErrConflict
	}
	if _, exists := m.usernames[p.Username]; exists {
		return dberr.ErrConflict
	}
	u.ID = uuid.New()
	p.ID = uuid.New()
	p.UserID = u.ID
	u.Profile = p
	m.byEmail[u.Email] = u
	m.byID[u.ID] = u
	m.usernames[p.Username] = struct{}{}
	return nil
}

func (m *memUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return u, nil
}

func (m *memUserRepo) FindByID(_ context.Context, id uuid.UUID) (*models.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return u, nil
}

type memSessionRepo struct {
	byHash map[string]*models.Session
}

func newMemSessionRepo() *memSessionRepo {
	return &memSessionRepo{byHash: make(map[string]*models.Session)}
}

func (m *memSessionRepo) Create(_ context.Context, s *models.Session) error {
	s.ID = uuid.New()
	m.byHash[s.TokenHash] = s
	return nil
}

func (m *memSessionRepo) FindByTokenHash(_ context.Context, hash string) (*models.Session, error) {
	s, ok := m.byHash[hash]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	return s, nil
}

func (m *memSessionRepo) Touch(_ context.Context, _ uuid.UUID, _ time.Time) error { return nil }

func (m *memSessionRepo) RevokeByTokenHash(_ context.Context, hash string, revokedAt time.Time) error {
	if s, ok := m.byHash[hash]; ok {
		s.RevokedAt = &revokedAt
	}
	return nil
}

func (m *memSessionRepo) ListActiveByUser(_ context.Context, _ uuid.UUID, _ time.Time) ([]models.Session, error) {
	return nil, nil
}

func (m *memSessionRepo) RevokeByIDAndUser(_ context.Context, _, _ uuid.UUID, _ time.Time) (string, error) {
	return "", nil
}

func (m *memSessionRepo) RevokeAllExceptByUser(_ context.Context, _, _ uuid.UUID, _ time.Time) ([]string, error) {
	return nil, nil
}

func (m *memSessionRepo) RevokeAllByUser(_ context.Context, userID uuid.UUID, revokedAt time.Time) ([]string, error) {
	var hashes []string
	for h, s := range m.byHash {
		if s.UserID == userID && s.RevokedAt == nil {
			s.RevokedAt = &revokedAt
			hashes = append(hashes, h)
		}
	}
	return hashes, nil
}

type memProfileRepo struct {
	users *memUserRepo
}

func (m *memProfileRepo) ExistsByUsername(_ context.Context, username string) (bool, error) {
	_, exists := m.users.usernames[username]
	return exists, nil
}

func (m *memProfileRepo) FindByUserID(_ context.Context, _ uuid.UUID) (*models.Profile, error) {
	return nil, dberr.ErrNotFound
}

func (m *memProfileRepo) FindPublicByUsername(_ context.Context, _ string) (*models.Profile, error) {
	return nil, dberr.ErrNotFound
}

func (m *memProfileRepo) ListPublishedUsernames(_ context.Context, _ int) ([]profilerepo.PublishedProfileEntry, error) {
	return nil, nil
}

func (m *memProfileRepo) Update(_ context.Context, _ *models.Profile) error { return nil }

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := authsvc.HashPassword("supersecret123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	ok, err := authsvc.VerifyPassword("supersecret123", hash)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword valid = %v, err = %v", ok, err)
	}
	ok, err = authsvc.VerifyPassword("wrongpass", hash)
	if err != nil || ok {
		t.Fatalf("VerifyPassword invalid = %v, err = %v", ok, err)
	}
}

func TestAuthServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	users := newMemUserRepo()
	sessions := newMemSessionRepo()
	profiles := &memProfileRepo{users: users}
	svc := authsvc.NewAuthService(users, sessions, profiles, nil)

	// Reject registration without accepting terms
	if _, err := svc.Register(ctx, authsvc.RegisterInput{
		Email:         "noterms@example.com",
		Password:      "password123",
		Username:      "noterms",
		AcceptedTerms: false,
	}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput when terms not accepted, got %v", err)
	}

	reg, err := svc.Register(ctx, authsvc.RegisterInput{
		Email:         "Alex@Example.com",
		Password:      "password123",
		Username:      "alexdev",
		DisplayName:   "Alex",
		AcceptedTerms: true,
	}, authsvc.ClientMeta{DeviceID: "dev-1", IPAddress: "127.0.0.1"})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if reg.RawToken == "" || reg.User.Profile.Username != "alexdev" {
		t.Fatalf("unexpected register result: %+v", reg)
	}
	if reg.User.TermsAcceptedAt == nil || reg.User.TermsVersion != authsvc.CurrentTermsVersion {
		t.Fatalf("expected terms acceptance stamped, got at=%v version=%q", reg.User.TermsAcceptedAt, reg.User.TermsVersion)
	}

	// Duplicate username on profiles returns ErrUsernameNotAvailable
	if _, err := svc.Register(ctx, authsvc.RegisterInput{
		Email:         "other@example.com",
		Password:      "password123",
		Username:      "alexdev",
		AcceptedTerms: true,
	}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrUsernameNotAvailable) {
		t.Fatalf("expected ErrUsernameNotAvailable, got %v", err)
	}

	// Authenticate with issued token
	p, err := svc.Authenticate(ctx, reg.RawToken)
	if err != nil || p.Username != "alexdev" {
		t.Fatalf("Authenticate: %v, principal=%+v", err, p)
	}

	// Login issues a second session
	loginRes, err := svc.Login(ctx, authsvc.LoginInput{
		Email:    "alex@example.com",
		Password: "password123",
	}, authsvc.ClientMeta{DeviceID: "dev-2"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	// Logout single session
	if err := svc.Logout(ctx, reg.RawToken); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := svc.Authenticate(ctx, reg.RawToken); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("expected ErrUnauthenticated after Logout, got %v", err)
	}

	// Second session still valid until LogoutAll
	if _, err := svc.Authenticate(ctx, loginRes.RawToken); err != nil {
		t.Fatalf("expected second session valid, got %v", err)
	}
	if err := svc.LogoutAll(ctx, reg.User.ID); err != nil {
		t.Fatalf("LogoutAll: %v", err)
	}
	if _, err := svc.Authenticate(ctx, loginRes.RawToken); !errors.Is(err, shared.ErrUnauthenticated) {
		t.Fatalf("expected ErrUnauthenticated after LogoutAll, got %v", err)
	}

	// DeleteAccount rejects wrong confirmation text
	if err := svc.DeleteAccount(ctx, reg.User.ID, authsvc.DeleteAccountInput{
		Confirmation: "delete",
		Reason:       "testing cleanup",
	}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for lowercase delete, got %v", err)
	}

	// DeleteAccount rejects missing/short reason
	if err := svc.DeleteAccount(ctx, reg.User.ID, authsvc.DeleteAccountInput{
		Confirmation: "DELETE",
		Reason:       "  ",
	}, authsvc.ClientMeta{}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for missing reason, got %v", err)
	}

	// DeleteAccount succeeds with exact DELETE confirmation
	if err := svc.DeleteAccount(ctx, reg.User.ID, authsvc.DeleteAccountInput{
		Confirmation: "DELETE",
		Reason:       "testing cleanup",
	}, authsvc.ClientMeta{IPAddress: "127.0.0.1"}); err != nil {
		t.Fatalf("DeleteAccount: %v", err)
	}
	if _, err := users.FindByID(ctx, reg.User.ID); !errors.Is(err, dberr.ErrNotFound) {
		t.Fatalf("expected user removed from active lookups after soft delete, got %v", err)
	}
	if len(users.deletions) != 1 {
		t.Fatalf("expected 1 AccountDeletionEvent recorded, got %d", len(users.deletions))
	}
	ev := users.deletions[0]
	if ev.UserID != reg.User.ID || ev.ConfirmationMethod != "typed_delete" || ev.Reason != "testing cleanup" || ev.IPAddress != "127.0.0.1" || ev.ConfirmedAt.IsZero() {
		t.Fatalf("unexpected AccountDeletionEvent: %+v", ev)
	}
}
