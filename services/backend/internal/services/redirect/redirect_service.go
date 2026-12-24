package redirect

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	linkrepo "github.com/vivek6201/biolynq/internal/repository/link"
	"github.com/vivek6201/biolynq/internal/shared"
)

const (
	redirectCacheTTL         = 5 * time.Minute
	redirectNegativeCacheTTL = 60 * time.Second
	clickQueueCapacity       = 8192
	clickWorkerCount         = 4
	clickBatchSize           = 100
	clickFlushInterval       = 100 * time.Millisecond
	clickPublishTimeout      = 500 * time.Millisecond
)

// RedirectTarget holds the cached destination metadata for a short link or bio link.
type RedirectTarget struct {
	TargetType  models.AnalyticsTargetType `json:"target_type"`
	TargetID    uuid.UUID                  `json:"target_id"`
	OwnerUserID uuid.UUID                  `json:"owner_user_id"`
	URL         string                     `json:"url"`
	IsActive    bool                       `json:"is_active"`
	ExpiresAt   *time.Time                 `json:"expires_at,omitempty"`
}

// ClickRequestMeta holds HTTP request attributes captured for click telemetry.
type ClickRequestMeta struct {
	RawIP       string
	UserAgent   string
	Referer     string
	UTMSource   string
	UTMMedium   string
	UTMCampaign string
}

// RedirectService resolves redirect targets with cache-aside + singleflight
// and batches click telemetry through a fixed-size worker pool so redirects
// always fire immediately without unbounded goroutine growth.
type RedirectService struct {
	shortLinks linkrepo.ShortLinkRepository
	bioLinks   linkrepo.BioLinkRepository
	cache      *cache.Cache
	keys       cache.Keys
	publisher  ClickEventPublisher

	clickCh       chan models.RawClickEvent
	droppedClicks atomic.Uint64
	wg            sync.WaitGroup
	mu            sync.RWMutex
	closed        bool
}

// NewRedirectService constructs a RedirectService and starts its regulated batch workers.
func NewRedirectService(
	shortLinks linkrepo.ShortLinkRepository,
	bioLinks linkrepo.BioLinkRepository,
	cacheStore *cache.Cache,
	publisher ClickEventPublisher,
) *RedirectService {
	s := &RedirectService{
		shortLinks: shortLinks,
		bioLinks:   bioLinks,
		cache:      cacheStore,
		publisher:  publisher,
	}

	if publisher != nil {
		s.clickCh = make(chan models.RawClickEvent, clickQueueCapacity)
		for range clickWorkerCount {
			s.wg.Add(1)
			go s.runClickWorker()
		}
	}

	return s
}

// ResolveShortLink resolves an active, non-expired short link by code.
func (s *RedirectService) ResolveShortLink(ctx context.Context, code string) (*RedirectTarget, error) {
	normalized := strings.ToLower(strings.TrimSpace(code))
	if normalized == "" {
		return nil, shared.ErrRedirectNotFound
	}

	loader := func(loadCtx context.Context) (RedirectTarget, error) {
		sl, err := s.shortLinks.FindByCode(loadCtx, normalized)
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return RedirectTarget{}, cache.ErrCacheNotFound
			}
			return RedirectTarget{}, err
		}
		if !sl.IsActive {
			return RedirectTarget{}, cache.ErrCacheNotFound
		}
		return RedirectTarget{
			TargetType:  models.AnalyticsTargetShortLink,
			TargetID:    sl.ID,
			OwnerUserID: sl.UserID,
			URL:         sl.TargetURL,
			IsActive:    sl.IsActive,
			ExpiresAt:   sl.ExpiresAt,
		}, nil
	}

	target, err := s.loadTarget(ctx, s.keys.Build("redirect", "short", normalized), loader)
	if err != nil {
		return nil, err
	}
	if !target.IsActive || (target.ExpiresAt != nil && !target.ExpiresAt.After(time.Now().UTC())) {
		return nil, shared.ErrRedirectNotFound
	}
	return target, nil
}

// ResolveBioLink resolves an active bio link by ID.
func (s *RedirectService) ResolveBioLink(ctx context.Context, linkID uuid.UUID) (*RedirectTarget, error) {
	loader := func(loadCtx context.Context) (RedirectTarget, error) {
		t, err := s.bioLinks.FindActiveTargetByID(loadCtx, linkID)
		if err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return RedirectTarget{}, cache.ErrCacheNotFound
			}
			return RedirectTarget{}, err
		}
		if !t.IsActive {
			return RedirectTarget{}, cache.ErrCacheNotFound
		}
		return RedirectTarget{
			TargetType:  models.AnalyticsTargetBioLink,
			TargetID:    t.LinkID,
			OwnerUserID: t.OwnerUserID,
			URL:         t.URL,
			IsActive:    t.IsActive,
		}, nil
	}

	target, err := s.loadTarget(ctx, s.keys.Build("redirect", "bio", linkID.String()), loader)
	if err != nil {
		return nil, err
	}
	if !target.IsActive {
		return nil, shared.ErrRedirectNotFound
	}
	return target, nil
}

// TrackClick enqueues a click event non-blockingly onto the bounded worker pool.
// Redirects never block even if the stream backend is slow or down.
func (s *RedirectService) TrackClick(_ context.Context, target *RedirectTarget, meta ClickRequestMeta) {
	if s.publisher == nil || target == nil {
		return
	}

	ev := models.RawClickEvent{
		TargetType:  target.TargetType,
		TargetID:    target.TargetID,
		OwnerUserID: target.OwnerUserID,
		RawIP:       meta.RawIP,
		UserAgent:   meta.UserAgent,
		Referer:     meta.Referer,
		UTMSource:   meta.UTMSource,
		UTMMedium:   meta.UTMMedium,
		UTMCampaign: meta.UTMCampaign,
		OccurredAt:  time.Now().UTC(),
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed || s.clickCh == nil {
		return
	}

	select {
	case s.clickCh <- ev:
	default:
		dropped := s.droppedClicks.Add(1)
		slog.Warn("click telemetry queue full, dropping event", "target_type", ev.TargetType, "target_id", ev.TargetID, "dropped_total", dropped)
	}
}

// TrackProfileView enqueues a non-blocking profile_view telemetry event.
func (s *RedirectService) TrackProfileView(ctx context.Context, profileID, ownerUserID uuid.UUID, meta ClickRequestMeta) {
	s.TrackClick(ctx, &RedirectTarget{
		TargetType:  models.AnalyticsTargetProfileView,
		TargetID:    profileID,
		OwnerUserID: ownerUserID,
	}, meta)
}

// DroppedClicks returns the total number of telemetry events dropped due to queue saturation.
func (s *RedirectService) DroppedClicks() uint64 {
	return s.droppedClicks.Load()
}

// Close stops accepting new async jobs and waits for all queued click batches to flush.
func (s *RedirectService) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	if s.clickCh != nil {
		close(s.clickCh)
	}
	s.mu.Unlock()

	s.wg.Wait()
}

func (s *RedirectService) runClickWorker() {
	defer s.wg.Done()

	batch := make([]models.RawClickEvent, 0, clickBatchSize)
	ticker := time.NewTicker(clickFlushInterval)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}
		s.publishBatch(batch)
		batch = batch[:0]
	}

	for {
		select {
		case ev, ok := <-s.clickCh:
			if !ok {
				flush()
				return
			}
			batch = append(batch, ev)
			if len(batch) >= clickBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (s *RedirectService) publishBatch(batch []models.RawClickEvent) {
	pubCtx, cancel := context.WithTimeout(context.Background(), clickPublishTimeout)
	defer cancel()

	if err := s.publisher.PublishClickBatch(pubCtx, batch); err != nil {
		slog.Warn("failed to publish click telemetry batch", "batch_size", len(batch), "error", err)
	}
}

func (s *RedirectService) loadTarget(
	ctx context.Context,
	cacheKey string,
	loader func(context.Context) (RedirectTarget, error),
) (*RedirectTarget, error) {
	var target RedirectTarget
	var err error
	if s.cache != nil {
		target, err = cache.GetOrSet(ctx, s.cache, cacheKey, redirectCacheTTL, redirectNegativeCacheTTL, loader)
	} else {
		target, err = loader(ctx)
	}
	if err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return nil, shared.ErrRedirectNotFound
		}
		return nil, err
	}
	return &target, nil
}
