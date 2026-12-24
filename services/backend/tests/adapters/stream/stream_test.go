package stream_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/models"
)

type spyStreamPublisher struct {
	streamName string
	payload    any
	batch      []any
}

func (s *spyStreamPublisher) Publish(_ context.Context, streamName string, values map[string]any) (string, error) {
	s.streamName = streamName
	s.payload = values
	return "1-0", nil
}

func (s *spyStreamPublisher) PublishJSON(_ context.Context, streamName string, payload any) (string, error) {
	s.streamName = streamName
	s.payload = payload
	return "1-0", nil
}

func (s *spyStreamPublisher) PublishJSONBatch(_ context.Context, streamName string, payloads []any) error {
	s.streamName = streamName
	s.batch = append(s.batch, payloads...)
	return nil
}

func TestStreamKeyAndTelemetryPublisher(t *testing.T) {
	if got := stream.StreamKey("clicks"); got != "bl:v1:stream:clicks" {
		t.Fatalf("StreamKey = %q, want bl:v1:stream:clicks", got)
	}

	spy := &spyStreamPublisher{}
	pub := stream.NewTelemetryPublisher(spy)

	ev := models.RawClickEvent{
		TargetType:  models.AnalyticsTargetShortLink,
		TargetID:    uuid.New(),
		OwnerUserID: uuid.New(),
		RawIP:       "1.2.3.4",
		UTMSource:   "youtube",
	}
	if err := pub.PublishClickBatch(context.Background(), []models.RawClickEvent{ev}); err != nil {
		t.Fatalf("PublishClickBatch: %v", err)
	}
	if spy.streamName != stream.ClickStreamName || len(spy.batch) != 1 {
		t.Fatalf("unexpected stream=%q batch=%d", spy.streamName, len(spy.batch))
	}

	raw, err := json.Marshal(spy.batch[0])
	if err != nil || len(raw) == 0 {
		t.Fatalf("marshal payload failed: %v", err)
	}
}
