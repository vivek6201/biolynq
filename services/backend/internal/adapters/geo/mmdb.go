package geo

import (
	"fmt"
	"net"
	"strings"

	"github.com/oschwald/maxminddb-golang"

	"github.com/vivek6201/biolynq/internal/services/telemetry"
)

// mmdbRecord matches the subset of fields exposed by both DB-IP City Lite
// and MaxMind GeoLite2-City .mmdb databases.
type mmdbRecord struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
	Subdivisions []struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"subdivisions"`
	City struct {
		Names map[string]string `maxminddb:"names"`
	} `maxminddb:"city"`
}

// MMDBResolver implements telemetry.GeoResolver backed by a local .mmdb file.
// Readers from maxminddb-golang are safe for concurrent use across goroutines.
type MMDBResolver struct {
	reader *maxminddb.Reader
}

// OpenMMDB opens and memory-maps a MaxMind / DB-IP .mmdb database file.
func OpenMMDB(path string) (*MMDBResolver, error) {
	cleaned := strings.TrimSpace(path)
	if cleaned == "" {
		return nil, fmt.Errorf("geoip mmdb path is empty")
	}
	reader, err := maxminddb.Open(cleaned)
	if err != nil {
		return nil, fmt.Errorf("open geoip mmdb %q: %w", cleaned, err)
	}
	return &MMDBResolver{reader: reader}, nil
}

// Resolve looks up country (ISO-2), region, and city for the given IP string.
func (r *MMDBResolver) Resolve(rawIP string) telemetry.GeoInfo {
	if r == nil || r.reader == nil {
		return telemetry.GeoInfo{}
	}
	ip := net.ParseIP(strings.TrimSpace(rawIP))
	if ip == nil || ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() {
		return telemetry.GeoInfo{}
	}

	var rec mmdbRecord
	if err := r.reader.Lookup(ip, &rec); err != nil {
		return telemetry.GeoInfo{}
	}

	var region string
	if len(rec.Subdivisions) > 0 {
		region = rec.Subdivisions[0].Names["en"]
	}

	return telemetry.GeoInfo{
		Country: rec.Country.ISOCode,
		Region:  region,
		City:    rec.City.Names["en"],
	}
}

// Close releases the underlying memory-mapped reader.
func (r *MMDBResolver) Close() error {
	if r == nil || r.reader == nil {
		return nil
	}
	return r.reader.Close()
}
