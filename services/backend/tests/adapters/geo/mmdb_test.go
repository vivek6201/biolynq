package geo_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vivek6201/biolynq/internal/adapters/geo"
)

func TestMMDBResolver(t *testing.T) {
	mmdbPath := filepath.Join("..", "..", "..", "..", "..", "dbip-city-lite.mmdb")
	if _, err := os.Stat(mmdbPath); err != nil {
		t.Skipf("skipping mmdb integration test: %s not found", mmdbPath)
	}

	resolver, err := geo.OpenMMDB(mmdbPath)
	if err != nil {
		t.Fatalf("OpenMMDB failed: %v", err)
	}
	defer resolver.Close()

	// Public IPs should resolve to a 2-letter ISO country code.
	for _, ip := range []string{"8.8.8.8", "1.1.1.1", "49.36.0.1"} {
		info := resolver.Resolve(ip)
		t.Logf("ip=%s -> country=%q region=%q city=%q", ip, info.Country, info.Region, info.City)
		if len(info.Country) != 2 {
			t.Errorf("expected 2-letter country for %s, got %q", ip, info.Country)
		}
	}

	// Private / loopback / invalid IPs should return empty GeoInfo.
	for _, ip := range []string{"127.0.0.1", "192.168.1.1", "10.0.0.5", "not-an-ip", ""} {
		info := resolver.Resolve(ip)
		if info.Country != "" || info.Region != "" || info.City != "" {
			t.Errorf("expected empty GeoInfo for %q, got %+v", ip, info)
		}
	}
}
