package telemetry

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mileusna/useragent"

	"github.com/vivek6201/biolynq/internal/models"
)

// GeoInfo holds optional resolved geolocation fields for an IP address.
type GeoInfo struct {
	Country string
	Region  string
	City    string
}

// GeoResolver resolves an IP address to coarse geolocation metadata.
// Implementations should be safe for concurrent use and fast (in-memory DB lookup).
type GeoResolver interface {
	Resolve(ip string) GeoInfo
}

// EnrichClickEvent converts a raw telemetry event into an enriched ClickEvent
// suitable for persistent storage. RawIP is hashed with dailySalt and never stored.
func EnrichClickEvent(ev models.RawClickEvent, dailySalt string, geo GeoResolver) models.ClickEvent {
	occurredAt := ev.OccurredAt.UTC()
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}

	ua := useragent.Parse(ev.UserAgent)
	deviceType := classifyDevice(ua)

	var geoInfo GeoInfo
	if geo != nil && ev.RawIP != "" {
		geoInfo = geo.Resolve(ev.RawIP)
	}

	return models.ClickEvent{
		TargetType:     ev.TargetType,
		TargetID:       ev.TargetID,
		OwnerUserID:    ev.OwnerUserID,
		Country:        truncate(strings.ToUpper(strings.TrimSpace(geoInfo.Country)), 2),
		Region:         truncate(strings.TrimSpace(geoInfo.Region), 120),
		City:           truncate(strings.TrimSpace(geoInfo.City), 120),
		DeviceType:     deviceType,
		OS:             truncate(ua.OS, 64),
		Browser:        truncate(ua.Name, 64),
		ReferrerDomain: truncate(extractReferrerDomain(ev.Referer), 255),
		UTMSource:      truncate(strings.TrimSpace(ev.UTMSource), 120),
		UTMMedium:      truncate(strings.TrimSpace(ev.UTMMedium), 120),
		UTMCampaign:    truncate(strings.TrimSpace(ev.UTMCampaign), 120),
		IPHash:         hashVisitorIP(ev.RawIP, ev.UserAgent, dailySalt),
		IsBot:          ua.Bot,
		OccurredAt:     occurredAt,
	}
}

func classifyDevice(ua useragent.UserAgent) string {
	switch {
	case ua.Bot:
		return "bot"
	case ua.Tablet:
		return "tablet"
	case ua.Mobile:
		return "mobile"
	case ua.Desktop:
		return "desktop"
	default:
		return "unknown"
	}
}

func extractReferrerDomain(rawReferer string) string {
	trimmed := strings.TrimSpace(rawReferer)
	if trimmed == "" {
		return ""
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	host = strings.TrimPrefix(host, "www.")
	return host
}

func hashVisitorIP(rawIP, userAgent, salt string) string {
	if rawIP == "" && userAgent == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(rawIP + "|" + userAgent + "|" + salt))
	return hex.EncodeToString(sum[:])
}

func truncate(s string, maxLen int) string {
	if utf8.RuneCountInString(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxLen])
}
