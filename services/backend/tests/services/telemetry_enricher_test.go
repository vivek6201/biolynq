package services_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/services/telemetry"
)

type stubGeoResolver struct {
	info telemetry.GeoInfo
}

func (s stubGeoResolver) Resolve(string) telemetry.GeoInfo {
	return s.info
}

func TestEnrichClickEventDetailed(t *testing.T) {
	ts := time.Date(2026, 12, 31, 10, 0, 0, 0, time.FixedZone("IST", 5*3600+30*60))
	geo := stubGeoResolver{
		info: telemetry.GeoInfo{
			Country: " in ",
			Region:  " Karnataka ",
			City:    " Bengaluru ",
		},
	}

	raw := models.RawClickEvent{
		TargetType:  "short_link",
		TargetID:    uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		OwnerUserID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		RawIP:       "203.0.113.10",
		UserAgent:   "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1",
		Referer:     "https://www.twitter.com/vivek6201/status/123",
		UTMSource:   " twitter ",
		UTMMedium:   "social",
		UTMCampaign: "launch",
		OccurredAt:  ts,
	}

	got := telemetry.EnrichClickEvent(raw, "daily-salt-1", geo)
	if got.Country != "IN" || got.Region != "Karnataka" || got.City != "Bengaluru" {
		t.Fatalf("unexpected geo fields: %+v", got)
	}
	if got.DeviceType != "mobile" {
		t.Fatalf("expected mobile device, got %q", got.DeviceType)
	}
	if got.IsBot {
		t.Fatalf("expected human traffic")
	}
	if got.ReferrerDomain != "twitter.com" {
		t.Fatalf("expected www-stripped referrer twitter.com, got %q", got.ReferrerDomain)
	}
	if got.UTMSource != "twitter" || got.UTMMedium != "social" || got.UTMCampaign != "launch" {
		t.Fatalf("unexpected utm fields: %+v", got)
	}
	if got.IPHash == "" || strings.Contains(got.IPHash, "203.0.113.10") {
		t.Fatalf("expected hashed IP without raw address, got %q", got.IPHash)
	}
	if got.OccurredAt.Location() != time.UTC {
		t.Fatalf("expected UTC OccurredAt, got %v", got.OccurredAt.Location())
	}

	// Changing daily salt rotates the IP hash
	rotated := telemetry.EnrichClickEvent(raw, "daily-salt-2", geo)
	if rotated.IPHash == got.IPHash {
		t.Fatalf("expected daily salt rotation to change IP hash")
	}

	// Bot detection + zero timestamp fallback + nil geo
	botEv := telemetry.EnrichClickEvent(models.RawClickEvent{
		UserAgent: "Googlebot/2.1 (+http://www.google.com/bot.html)",
		Referer:   "://invalid-url",
	}, "salt", nil)
	if !botEv.IsBot || botEv.DeviceType != "bot" {
		t.Fatalf("expected bot classification, got isBot=%v device=%q", botEv.IsBot, botEv.DeviceType)
	}
	if botEv.OccurredAt.IsZero() {
		t.Fatalf("expected zero OccurredAt to default to now")
	}
	if botEv.ReferrerDomain != "" {
		t.Fatalf("expected empty referrer domain on invalid URL, got %q", botEv.ReferrerDomain)
	}
	emptyEv := telemetry.EnrichClickEvent(models.RawClickEvent{}, "salt", nil)
	if emptyEv.IPHash != "" {
		t.Fatalf("expected empty IP hash when both IP and UA are empty, got %q", emptyEv.IPHash)
	}
}
