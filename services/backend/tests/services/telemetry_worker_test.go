package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/models"
	telemetryrepo "github.com/vivek6201/biolynq/internal/repository/telemetry"
	telemetrysvc "github.com/vivek6201/biolynq/internal/services/telemetry"
)

type spyStreamConsumer struct {
	acked []string
}

func (s *spyStreamConsumer) EnsureGroup(_ context.Context, _, _ string) error { return nil }
func (s *spyStreamConsumer) ReadGroup(_ context.Context, _, _, _ string, _ int64, _ time.Duration) ([]stream.Message, error) {
	return nil, nil
}
func (s *spyStreamConsumer) ReadPending(_ context.Context, _, _, _ string, _ int64) ([]stream.Message, error) {
	return nil, nil
}
func (s *spyStreamConsumer) ClaimOrphaned(_ context.Context, _, _, _ string, _ time.Duration, _ int64) ([]stream.Message, error) {
	return nil, nil
}
func (s *spyStreamConsumer) Ack(_ context.Context, _, _ string, ids ...string) error {
	s.acked = append(s.acked, ids...)
	return nil
}

type spyTelemetryRepo struct {
	fail        bool
	events      []models.ClickEvent
	linkRollups []telemetryrepo.LinkRollup
	appRollups  []telemetryrepo.AppRollup
}

func (s *spyTelemetryRepo) SaveBatch(_ context.Context, events []models.ClickEvent, linkRollups []telemetryrepo.LinkRollup, appRollups []telemetryrepo.AppRollup) error {
	if s.fail {
		return errors.New("db down")
	}
	s.events = append(s.events, events...)
	s.linkRollups = append(s.linkRollups, linkRollups...)
	s.appRollups = append(s.appRollups, appRollups...)
	return nil
}

type memVisitorTracker struct {
	seen map[string]bool
}

func (m *memVisitorTracker) IsNewVisitor(_ context.Context, key, member string, _ time.Duration) (bool, error) {
	k := key + "|" + member
	if m.seen[k] {
		return false, nil
	}
	m.seen[k] = true
	return true, nil
}

type staticGeo struct{}

func (staticGeo) Resolve(_ string) telemetrysvc.GeoInfo {
	return telemetrysvc.GeoInfo{Country: "in", Region: "Karnataka", City: "Bengaluru"}
}

func TestEnrichClickEvent(t *testing.T) {
	raw := models.RawClickEvent{
		TargetType:  models.AnalyticsTargetShortLink,
		TargetID:    uuid.New(),
		OwnerUserID: uuid.New(),
		RawIP:       "203.0.113.10",
		UserAgent:   "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
		Referer:     "https://www.instagram.com/some/post",
		UTMSource:   "instagram",
		OccurredAt:  time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC),
	}

	ev := telemetrysvc.EnrichClickEvent(raw, "salt-1", staticGeo{})
	if ev.Country != "IN" || ev.City != "Bengaluru" {
		t.Fatalf("unexpected geo: %+v", ev)
	}
	if ev.DeviceType != "mobile" || ev.ReferrerDomain != "instagram.com" || ev.IsBot {
		t.Fatalf("unexpected enrichment: device=%q ref=%q bot=%v", ev.DeviceType, ev.ReferrerDomain, ev.IsBot)
	}
	if ev.IPHash == "" || ev.IPHash == raw.RawIP {
		t.Fatalf("expected hashed IP, got %q", ev.IPHash)
	}

	botEv := telemetrysvc.EnrichClickEvent(models.RawClickEvent{
		RawIP:     "1.2.3.4",
		UserAgent: "Googlebot/2.1 (+http://www.google.com/bot.html)",
	}, "salt-1", nil)
	if !botEv.IsBot || botEv.DeviceType != "bot" {
		t.Fatalf("expected bot classification, got bot=%v device=%q", botEv.IsBot, botEv.DeviceType)
	}

	// UTF-8 safe truncation: multi-byte characters must remain valid UTF-8.
	utf8Ev := telemetrysvc.EnrichClickEvent(models.RawClickEvent{
		RawIP:       "1.2.3.4",
		UTMCampaign: string(make([]rune, 0)) + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン" + "日本語テストキャンペーン",
	}, "salt-1", nil)
	if len([]rune(utf8Ev.UTMCampaign)) > 120 {
		t.Fatalf("expected <= 120 runes, got %d", len([]rune(utf8Ev.UTMCampaign)))
	}
}

func TestTelemetryWorkerProcessMessages(t *testing.T) {
	ctx := context.Background()
	ownerID := uuid.New()
	shortID := uuid.New()
	ts := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	encode := func(ev models.RawClickEvent) string {
		b, _ := json.Marshal(ev)
		return string(b)
	}

	msgs := []stream.Message{
		{
			ID: "1-0",
			Values: map[string]any{"payload": encode(models.RawClickEvent{
				TargetType:  models.AnalyticsTargetShortLink,
				TargetID:    shortID,
				OwnerUserID: ownerID,
				RawIP:       "10.0.0.1",
				UserAgent:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
				OccurredAt:  ts,
			})},
		},
		{
			// Same visitor -> UniqueVisitors should stay 1
			ID: "2-0",
			Values: map[string]any{"payload": encode(models.RawClickEvent{
				TargetType:  models.AnalyticsTargetShortLink,
				TargetID:    shortID,
				OwnerUserID: ownerID,
				RawIP:       "10.0.0.1",
				UserAgent:   "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
				OccurredAt:  ts,
			})},
		},
	}

	// 1. When DB fails, messages MUST NOT be ACKed.
	failConsumer := &spyStreamConsumer{}
	failRepo := &spyTelemetryRepo{fail: true}
	wFail := telemetrysvc.NewTelemetryWorker(failConsumer, failRepo, &memVisitorTracker{seen: map[string]bool{}}, nil, "test-1", "salt")
	if err := wFail.ProcessMessages(ctx, msgs); err == nil {
		t.Fatal("expected error when repo fails")
	}
	if len(failConsumer.acked) != 0 {
		t.Fatalf("expected 0 ACKs on DB failure, got %v", failConsumer.acked)
	}

	// 2. When DB succeeds, events + rollups are saved and both messages are ACKed.
	okConsumer := &spyStreamConsumer{}
	okRepo := &spyTelemetryRepo{}
	wOK := telemetrysvc.NewTelemetryWorker(okConsumer, okRepo, &memVisitorTracker{seen: map[string]bool{}}, nil, "test-2", "salt")
	if err := wOK.ProcessMessages(ctx, msgs); err != nil {
		t.Fatalf("ProcessMessages: %v", err)
	}
	if len(okRepo.events) != 2 || len(okConsumer.acked) != 2 {
		t.Fatalf("events=%d acked=%d, want 2 each", len(okRepo.events), len(okConsumer.acked))
	}
	if len(okRepo.linkRollups) != 1 || okRepo.linkRollups[0].TotalClicks != 2 || okRepo.linkRollups[0].UniqueVisitors != 1 {
		t.Fatalf("unexpected linkRollups: %+v", okRepo.linkRollups)
	}
	if len(okRepo.appRollups) != 1 || okRepo.appRollups[0].TotalShortLinkClicks != 2 || okRepo.appRollups[0].UniqueVisitors != 1 {
		t.Fatalf("unexpected appRollups: %+v", okRepo.appRollups)
	}
}
