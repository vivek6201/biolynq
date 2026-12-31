package shared_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/vivek6201/biolynq/internal/shared"
)

type memStore struct {
	data    map[string][]byte
	lastTTL time.Duration
}

func newMemStore() *memStore {
	return &memStore{data: make(map[string][]byte)}
}

func (m *memStore) Get(_ context.Context, key string) ([]byte, error) {
	v, ok := m.data[key]
	if !ok {
		return nil, errors.New("miss")
	}
	return v, nil
}

func (m *memStore) Set(_ context.Context, key string, val []byte, ttl time.Duration) error {
	m.data[key] = val
	m.lastTTL = ttl
	return nil
}

func (m *memStore) Delete(_ context.Context, keys ...string) error {
	for _, k := range keys {
		delete(m.data, k)
	}
	return nil
}

func (m *memStore) DeletePrefix(_ context.Context, prefix string) error {
	for k := range m.data {
		if strings.HasPrefix(k, prefix) {
			delete(m.data, k)
		}
	}
	return nil
}

type samplePayload struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func TestReadWriteCachedJSON(t *testing.T) {
	ctx := context.Background()
	store := newMemStore()

	// Nil store guards
	if got, ok := shared.ReadCachedJSON[samplePayload](ctx, nil, "k"); ok || got != nil {
		t.Fatalf("expected miss on nil store")
	}
	shared.WriteCachedJSON(ctx, nil, "k", &samplePayload{Name: "a"}, time.Minute)

	// Invalid inputs skip write
	shared.WriteCachedJSON[samplePayload](ctx, store, "k1", nil, time.Minute)
	shared.WriteCachedJSON(ctx, store, "k2", &samplePayload{Name: "a"}, 0)
	if len(store.data) != 0 {
		t.Fatalf("expected no writes for nil val or non-positive ttl, got %d", len(store.data))
	}

	// Valid roundtrip
	in := &samplePayload{Name: "BioLynq", Count: 42}
	shared.WriteCachedJSON(ctx, store, "profile:1", in, 5*time.Minute)
	if store.lastTTL != 5*time.Minute {
		t.Fatalf("expected ttl 5m, got %v", store.lastTTL)
	}

	out, ok := shared.ReadCachedJSON[samplePayload](ctx, store, "profile:1")
	if !ok || out == nil {
		t.Fatalf("expected cache hit")
	}
	if out.Name != in.Name || out.Count != in.Count {
		t.Fatalf("roundtrip mismatch: got %+v, want %+v", out, in)
	}

	// Miss
	if _, ok := shared.ReadCachedJSON[samplePayload](ctx, store, "missing"); ok {
		t.Fatalf("expected miss for missing key")
	}

	// Corrupt JSON
	store.data["corrupt"] = []byte("{not-json")
	if _, ok := shared.ReadCachedJSON[samplePayload](ctx, store, "corrupt"); ok {
		t.Fatalf("expected miss on invalid JSON")
	}
}
