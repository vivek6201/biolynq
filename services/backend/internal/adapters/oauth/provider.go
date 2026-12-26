package oauth

import (
	"context"
	"strings"
)

// Profile is the normalized identity returned by any OAuth provider adapter.
type Profile struct {
	Provider       string
	ProviderUserID string
	Email          string
	EmailVerified  bool
	Name           string
	AvatarURL      string
}

// Provider defines the swappable contract for external OAuth login providers
// (Google, GitHub, Apple, etc.).
type Provider interface {
	Name() string
	AuthURL(state string) string
	Exchange(ctx context.Context, code string) (*Profile, error)
}

// Registry stores enabled OAuth providers keyed by lowercase provider name.
type Registry struct {
	providers map[string]Provider
}

// NewRegistry constructs an empty OAuth provider Registry.
func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]Provider)}
}

// Register adds a provider to the registry.
func (r *Registry) Register(p Provider) {
	if p == nil {
		return
	}
	r.providers[strings.ToLower(p.Name())] = p
}

// Get looks up a provider by name.
func (r *Registry) Get(name string) (Provider, bool) {
	p, ok := r.providers[strings.ToLower(strings.TrimSpace(name))]
	return p, ok
}
