package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	redirectsvc "github.com/vivek6201/biolynq/internal/services/redirect"
	"github.com/vivek6201/biolynq/internal/shared"
)

type spyClickPublisher struct {
	mu     sync.Mutex
	events []models.RawClickEvent
}

func (s *spyClickPublisher) PublishClickBatch(_ context.Context, events []models.RawClickEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, events...)
	return nil
}

func TestRedirectService(t *testing.T) {
	ctx := context.Background()
	shortRepo := newStubShortLinkRepo()
	bioRepo := newStubBioLinkRepo(shortRepo)
	pub := &spyClickPublisher{}

	ownerID := uuid.New()
	activeShort := &models.ShortLink{
		UserID:    ownerID,
		Code:      "promo26",
		TargetURL: "https://example.com/promo",
		IsActive:  true,
	}
	_ = shortRepo.Create(ctx, activeShort)

	past := time.Now().Add(-1 * time.Hour)
	expiredShort := &models.ShortLink{
		UserID:    ownerID,
		Code:      "old26",
		TargetURL: "https://example.com/old",
		IsActive:  true,
		ExpiresAt: &past,
	}
	_ = shortRepo.Create(ctx, expiredShort)

	bioLink := &models.BioLink{
		ProfileID: uuid.New(),
		Title:     "Docs",
		URL:       "https://example.com/docs",
		IsActive:  true,
	}
	_ = bioRepo.Create(ctx, bioLink)

	svc := redirectsvc.NewRedirectService(shortRepo, bioRepo, nil, pub)

	// 1. Active short link resolves and tracks click
	target, err := svc.ResolveShortLink(ctx, "promo26")
	if err != nil || target.URL != "https://example.com/promo" {
		t.Fatalf("ResolveShortLink: err=%v, target=%+v", err, target)
	}
	svc.TrackClick(ctx, target, redirectsvc.ClickRequestMeta{
		RawIP:     "1.2.3.4",
		UTMSource: "instagram",
	})
	svc.Close()

	if len(pub.events) != 1 || pub.events[0].UTMSource != "instagram" || pub.events[0].TargetType != models.AnalyticsTargetShortLink {
		t.Fatalf("unexpected click events: %+v", pub.events)
	}

	// 2. Expired short link returns ErrRedirectNotFound
	if _, err := svc.ResolveShortLink(ctx, "old26"); !errors.Is(err, shared.ErrRedirectNotFound) {
		t.Fatalf("expected ErrRedirectNotFound for expired link, got %v", err)
	}

	// 3. Active bio link resolves
	bioTarget, err := svc.ResolveBioLink(ctx, bioLink.ID)
	if err != nil || bioTarget.URL != "https://example.com/docs" || bioTarget.TargetType != models.AnalyticsTargetBioLink {
		t.Fatalf("ResolveBioLink: err=%v, target=%+v", err, bioTarget)
	}
}
