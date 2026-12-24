package stream

import (
	"context"
	"time"

	"github.com/vivek6201/biolynq/internal/models"
)

// TelemetryPublisher adapts the generic stream.Publisher to services.ClickEventPublisher.
type TelemetryPublisher struct {
	pub Publisher
}

// NewTelemetryPublisher constructs a TelemetryPublisher.
func NewTelemetryPublisher(pub Publisher) *TelemetryPublisher {
	if pub == nil {
		return nil
	}
	return &TelemetryPublisher{pub: pub}
}

// PublishClickBatch publishes a batch of RawClickEvents onto the "clicks" stream.
func (t *TelemetryPublisher) PublishClickBatch(ctx context.Context, events []models.RawClickEvent) error {
	if t == nil || t.pub == nil || len(events) == 0 {
		return nil
	}

	now := time.Now().UTC()
	payloads := make([]any, 0, len(events))
	for i := range events {
		if events[i].OccurredAt.IsZero() {
			events[i].OccurredAt = now
		}
		payloads = append(payloads, events[i])
	}
	return t.pub.PublishJSONBatch(ctx, ClickStreamName, payloads)
}
