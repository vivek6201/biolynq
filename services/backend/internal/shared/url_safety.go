package shared

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// ValidateTargetURL ensures a destination URL uses http/https and does not target
// localhost or private/loopback IP ranges.
func ValidateTargetURL(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fmt.Errorf("%w: url is required", ErrInvalidInput)
	}

	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil {
		return fmt.Errorf("%w: invalid url", ErrInvalidInput)
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("%w: url scheme must be http or https", ErrInvalidInput)
	}

	host := strings.ToLower(parsed.Hostname())
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".local") {
		return fmt.Errorf("%w: disallowed target host", ErrInvalidInput)
	}

	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			return fmt.Errorf("%w: private or loopback IP targets are not allowed", ErrInvalidInput)
		}
	}

	return nil
}

// ValidateAssetURL allows URLs hosted under the configured object storage public base URL
// (e.g., local RustFS in dev or Cloudflare R2 in prod), falling back to ValidateTargetURL otherwise.
func ValidateAssetURL(raw, publicBaseURL string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	base := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if base != "" && strings.HasPrefix(trimmed, base+"/") {
		if parsed, err := url.ParseRequestURI(trimmed); err == nil {
			scheme := strings.ToLower(parsed.Scheme)
			if scheme == "http" || scheme == "https" {
				return nil
			}
		}
	}
	return ValidateTargetURL(trimmed)
}
