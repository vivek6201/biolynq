package payment

import (
	"sort"
	"strings"
)

// Registry stores configured payment providers keyed by lowercase name,
// mirroring internal/adapters/oauth.Registry.
type Registry struct {
	providers   map[string]Provider
	defaultName string
}

// NewRegistry creates an empty payment provider Registry.
func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]Provider)}
}

// Register adds a provider to the registry. The first registered provider becomes
// the default unless SetDefault is called explicitly.
func (r *Registry) Register(p Provider) {
	if p == nil {
		return
	}
	name := strings.ToLower(strings.TrimSpace(p.Name()))
	if name == "" {
		return
	}
	r.providers[name] = p
	if r.defaultName == "" {
		r.defaultName = name
	}
}

// SetDefault selects the active provider used for new checkouts.
func (r *Registry) SetDefault(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if _, ok := r.providers[n]; !ok {
		return false
	}
	r.defaultName = n
	return true
}

// Get looks up a provider by name.
func (r *Registry) Get(name string) (Provider, bool) {
	p, ok := r.providers[strings.ToLower(strings.TrimSpace(name))]
	return p, ok
}

// Default returns the active checkout provider, or (nil, false) if none are configured.
func (r *Registry) Default() (Provider, bool) {
	if r.defaultName == "" {
		return nil, false
	}
	p, ok := r.providers[r.defaultName]
	return p, ok
}

// List returns sorted registered provider names.
func (r *Registry) List() []string {
	out := make([]string, 0, len(r.providers))
	for name := range r.providers {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
