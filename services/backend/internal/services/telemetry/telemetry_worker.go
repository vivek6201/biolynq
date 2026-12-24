package telemetry

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/cache"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/models"
	telemetryrepo "github.com/vivek6201/biolynq/internal/repository/telemetry"
)

const (
	TelemetryConsumerGroup = "telemetry-workers"
	workerBatchSize        = 200
	workerBlockDuration    = time.Second
	visitorHLLTTL          = 48 * time.Hour
	orphanClaimMinIdle     = 30 * time.Second
)

// UniqueVisitorTracker checks and records daily unique visitor hashes.
type UniqueVisitorTracker interface {
	IsNewVisitor(ctx context.Context, key, member string, ttl time.Duration) (bool, error)
}

// TelemetryWorker consumes raw click events from the stream, enriches them with a
// daily rotating IP hash salt, aggregates rollups, commits to Postgres, and ACKs.
type TelemetryWorker struct {
	consumer     stream.Consumer
	repo         telemetryrepo.Repository
	visitors     UniqueVisitorTracker
	geo          GeoResolver
	keys         cache.Keys
	streamName   string
	group        string
	consumerName string
	baseSecret   string
}

// NewTelemetryWorker constructs a TelemetryWorker.
func NewTelemetryWorker(
	consumer stream.Consumer,
	repo telemetryrepo.Repository,
	visitors UniqueVisitorTracker,
	geo GeoResolver,
	consumerName string,
	baseSecret string,
) *TelemetryWorker {
	if consumerName == "" {
		consumerName = "worker-" + uuid.NewString()[:8]
	}
	return &TelemetryWorker{
		consumer:     consumer,
		repo:         repo,
		visitors:     visitors,
		geo:          geo,
		streamName:   stream.ClickStreamName,
		group:        TelemetryConsumerGroup,
		consumerName: consumerName,
		baseSecret:   baseSecret,
	}
}

// Run ensures the consumer group exists, drains any pending un-acked messages
// from prior crashes, and continuously processes new batches until ctx is cancelled.
func (w *TelemetryWorker) Run(ctx context.Context) error {
	if err := w.consumer.EnsureGroup(ctx, w.streamName, w.group); err != nil {
		return err
	}

	w.drainPending(ctx)

	slog.Info("telemetry worker running", "stream", w.streamName, "group", w.group, "consumer", w.consumerName)

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		msgs, err := w.consumer.ReadGroup(ctx, w.streamName, w.group, w.consumerName, workerBatchSize, workerBlockDuration)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			slog.Warn("telemetry worker read error", "error", err)
			time.Sleep(500 * time.Millisecond)
			continue
		}
		if len(msgs) == 0 {
			continue
		}

		if err := w.ProcessMessages(ctx, msgs); err != nil {
			slog.Error("telemetry worker failed to process batch", "count", len(msgs), "error", err)
		}
	}
}

func (w *TelemetryWorker) drainPending(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		pending, err := w.consumer.ReadPending(ctx, w.streamName, w.group, w.consumerName, workerBatchSize)
		if err != nil || len(pending) == 0 {
			break
		}
		if err := w.ProcessMessages(ctx, pending); err != nil {
			slog.Warn("telemetry worker failed to drain pending batch", "count", len(pending), "error", err)
			return
		}
	}

	// Reclaim orphaned messages abandoned by crashed/replaced workers (new container HOSTNAME).
	for {
		if ctx.Err() != nil {
			return
		}
		claimed, err := w.consumer.ClaimOrphaned(ctx, w.streamName, w.group, w.consumerName, orphanClaimMinIdle, workerBatchSize)
		if err != nil || len(claimed) == 0 {
			return
		}
		if err := w.ProcessMessages(ctx, claimed); err != nil {
			slog.Warn("telemetry worker failed to process claimed orphaned batch", "count", len(claimed), "error", err)
			return
		}
	}
}

// ProcessMessages enriches a batch of stream messages, commits events + rollups to Postgres,
// and only acknowledges the stream IDs after the DB transaction succeeds.
func (w *TelemetryWorker) ProcessMessages(ctx context.Context, msgs []stream.Message) error {
	if len(msgs) == 0 {
		return nil
	}

	type linkKey struct {
		targetType models.AnalyticsTargetType
		targetID   uuid.UUID
		statDate   string
	}

	events := make([]models.ClickEvent, 0, len(msgs))
	ackIDs := make([]string, 0, len(msgs))
	linkMap := make(map[linkKey]*telemetryrepo.LinkRollup)
	appMap := make(map[string]*telemetryrepo.AppRollup)
	seenLinkInBatch := make(map[string]struct{})
	seenAppInBatch := make(map[string]struct{})

	for _, msg := range msgs {
		rawPayload, ok := msg.Values["payload"].(string)
		if !ok || rawPayload == "" {
			slog.Warn("skipping malformed stream message (missing payload)", "id", msg.ID)
			ackIDs = append(ackIDs, msg.ID)
			continue
		}

		var raw models.RawClickEvent
		if err := json.Unmarshal([]byte(rawPayload), &raw); err != nil {
			slog.Warn("skipping malformed stream message (invalid json)", "id", msg.ID, "error", err)
			ackIDs = append(ackIDs, msg.ID)
			continue
		}

		evTime := raw.OccurredAt.UTC()
		if evTime.IsZero() {
			evTime = time.Now().UTC()
		}
		dayStr := evTime.Format("2006-01-02")
		dayDate, _ := time.Parse("2006-01-02", dayStr)

		dailySalt := deriveDailySalt(w.baseSecret, dayStr)
		ev := EnrichClickEvent(raw, dailySalt, w.geo)
		events = append(events, ev)
		ackIDs = append(ackIDs, msg.ID)

		isNewLinkVisitor := false
		isNewAppVisitor := false
		if w.visitors != nil && ev.IPHash != "" && !ev.IsBot {
			lKey := w.keys.Build("hll", string(ev.TargetType), ev.TargetID.String(), dayStr)
			lBatchKey := lKey + "|" + ev.IPHash
			if _, dup := seenLinkInBatch[lBatchKey]; !dup {
				seenLinkInBatch[lBatchKey] = struct{}{}
				if isNew, err := w.visitors.IsNewVisitor(ctx, lKey, ev.IPHash, visitorHLLTTL); err == nil {
					isNewLinkVisitor = isNew
				}
			}

			aKey := w.keys.Build("hll", "app", dayStr)
			aBatchKey := aKey + "|" + ev.IPHash
			if _, dup := seenAppInBatch[aBatchKey]; !dup {
				seenAppInBatch[aBatchKey] = struct{}{}
				if isNew, err := w.visitors.IsNewVisitor(ctx, aKey, ev.IPHash, visitorHLLTTL); err == nil {
					isNewAppVisitor = isNew
				}
			}
		}

		lk := linkKey{targetType: ev.TargetType, targetID: ev.TargetID, statDate: dayStr}
		lr, exists := linkMap[lk]
		if !exists {
			lr = &telemetryrepo.LinkRollup{
				TargetType:  ev.TargetType,
				TargetID:    ev.TargetID,
				StatDate:    dayDate,
				OwnerUserID: ev.OwnerUserID,
			}
			linkMap[lk] = lr
		}
		lr.TotalClicks++
		if ev.IsBot {
			lr.BotClicks++
		}
		if isNewLinkVisitor {
			lr.UniqueVisitors++
		}

		ar, exists := appMap[dayStr]
		if !exists {
			ar = &telemetryrepo.AppRollup{StatDate: dayDate}
			appMap[dayStr] = ar
		}
		switch ev.TargetType {
		case models.AnalyticsTargetProfileView:
			ar.TotalProfileViews++
		case models.AnalyticsTargetBioLink:
			ar.TotalBioLinkClicks++
		case models.AnalyticsTargetShortLink:
			ar.TotalShortLinkClicks++
		}
		if ev.IsBot {
			ar.BotClicks++
		}
		if isNewAppVisitor {
			ar.UniqueVisitors++
		}
	}

	linkRollups := make([]telemetryrepo.LinkRollup, 0, len(linkMap))
	for _, lr := range linkMap {
		linkRollups = append(linkRollups, *lr)
	}
	appRollups := make([]telemetryrepo.AppRollup, 0, len(appMap))
	for _, ar := range appMap {
		appRollups = append(appRollups, *ar)
	}

	if err := w.repo.SaveBatch(ctx, events, linkRollups, appRollups); err != nil {
		return err
	}

	return w.consumer.Ack(ctx, w.streamName, w.group, ackIDs...)
}

func deriveDailySalt(baseSecret, dayStr string) string {
	mac := hmac.New(sha256.New, []byte(baseSecret))
	_, _ = mac.Write([]byte("telemetry:" + dayStr))
	return hex.EncodeToString(mac.Sum(nil))
}
