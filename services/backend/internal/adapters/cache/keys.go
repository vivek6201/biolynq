package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
)

const keyNamespace = "bl:v1"

// Keys provides deterministic, namespaced dynamic Redis key generation.
type Keys struct{}

// Build dynamically constructs a namespaced Redis key from arbitrary segments.
// Segments are trimmed and colons inside individual values are escaped to prevent key injection.
func (Keys) Build(parts ...any) string {
	cleaned := make([]string, 0, len(parts)+1)
	cleaned = append(cleaned, keyNamespace)
	for _, p := range parts {
		s := strings.TrimSpace(fmt.Sprint(p))
		if s == "" {
			continue
		}
		s = strings.ReplaceAll(s, ":", "_")
		cleaned = append(cleaned, s)
	}
	return strings.Join(cleaned, ":")
}

// BuildWithParams constructs a deterministic Redis key for dynamic query/filter parameters
// by sorting parameter keys alphabetically.
func (k Keys) BuildWithParams(params map[string]string, parts ...any) string {
	base := k.Build(parts...)
	if len(params) == 0 {
		return base
	}

	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, url.QueryEscape(key)+"="+url.QueryEscape(params[key]))
	}
	return base + "?" + strings.Join(pairs, "&")
}

// Hash produces a short, fixed-length namespaced key from arbitrary inputs.
func (Keys) Hash(namespace string, inputs ...string) string {
	h := sha256.New()
	for _, in := range inputs {
		_, _ = h.Write([]byte(in))
		_, _ = h.Write([]byte{0})
	}
	digest := hex.EncodeToString(h.Sum(nil))[:24]
	ns := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(namespace)), ":", "_")
	if ns == "" {
		ns = "hash"
	}
	return fmt.Sprintf("%s:%s:%s", keyNamespace, ns, digest)
}
