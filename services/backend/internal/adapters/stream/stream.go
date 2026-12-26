package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const (
	streamNamespace   = "bl:v1:stream"
	defaultMaxLen     = 100000
	ClickStreamName   = "clicks"
	EmailStreamName   = "emails"
	AuditStreamName   = "audit_logs"
	WebhookStreamName = "webhooks"
)

// Message represents a single entry read from a stream.
type Message struct {
	ID     string
	Values map[string]any
}

// Publisher defines a generic event/job publishing contract for any stream or queue.
type Publisher interface {
	Publish(ctx context.Context, streamName string, values map[string]any) (string, error)
	PublishJSON(ctx context.Context, streamName string, payload any) (string, error)
	PublishJSONBatch(ctx context.Context, streamName string, payloads []any) error
}

// Consumer defines consumer-group operations for background workers.
type Consumer interface {
	EnsureGroup(ctx context.Context, streamName, group string) error
	ReadGroup(ctx context.Context, streamName, group, consumer string, count int64, block time.Duration) ([]Message, error)
	ReadPending(ctx context.Context, streamName, group, consumer string, count int64) ([]Message, error)
	ClaimOrphaned(ctx context.Context, streamName, group, consumer string, minIdle time.Duration, count int64) ([]Message, error)
	Ack(ctx context.Context, streamName, group string, ids ...string) error
}

// RedisStream implements Publisher and Consumer using Redis Streams.
type RedisStream struct {
	rdb    *goredis.Client
	maxLen int64
}

// NewRedisStream constructs a RedisStream adapter from an existing go-redis client.
func NewRedisStream(rdb *goredis.Client) *RedisStream {
	if rdb == nil {
		return nil
	}
	return &RedisStream{
		rdb:    rdb,
		maxLen: defaultMaxLen,
	}
}

// StreamKey returns the namespaced Redis Stream key (e.g. bl:v1:stream:clicks).
func StreamKey(streamName string) string {
	name := strings.ToLower(strings.TrimSpace(streamName))
	if strings.HasPrefix(name, streamNamespace+":") {
		return name
	}
	return fmt.Sprintf("%s:%s", streamNamespace, name)
}

// Publish appends an arbitrary key-value map to the target stream.
func (s *RedisStream) Publish(ctx context.Context, streamName string, values map[string]any) (string, error) {
	if s == nil || s.rdb == nil {
		return "", nil
	}
	return s.rdb.XAdd(ctx, &goredis.XAddArgs{
		Stream: StreamKey(streamName),
		MaxLen: s.maxLen,
		Approx: true,
		Values: values,
	}).Result()
}

// PublishJSON marshals any Go struct/value into JSON and publishes it under the "payload" field.
func (s *RedisStream) PublishJSON(ctx context.Context, streamName string, payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal stream payload: %w", err)
	}
	return s.Publish(ctx, streamName, map[string]any{
		"payload":    string(raw),
		"emitted_at": time.Now().UTC().Format(time.RFC3339Nano),
	})
}

// PublishJSONBatch marshals and appends multiple payloads in a single Redis pipeline.
func (s *RedisStream) PublishJSONBatch(ctx context.Context, streamName string, payloads []any) error {
	if s == nil || s.rdb == nil || len(payloads) == 0 {
		return nil
	}

	key := StreamKey(streamName)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	pipe := s.rdb.Pipeline()

	for _, p := range payloads {
		raw, err := json.Marshal(p)
		if err != nil {
			return fmt.Errorf("marshal stream batch payload: %w", err)
		}
		pipe.XAdd(ctx, &goredis.XAddArgs{
			Stream: key,
			MaxLen: s.maxLen,
			Approx: true,
			Values: map[string]any{
				"payload":    string(raw),
				"emitted_at": now,
			},
		})
	}

	_, err := pipe.Exec(ctx)
	return err
}

// EnsureGroup creates the consumer group if it does not already exist.
func (s *RedisStream) EnsureGroup(ctx context.Context, streamName, group string) error {
	if s == nil || s.rdb == nil {
		return nil
	}
	err := s.rdb.XGroupCreateMkStream(ctx, StreamKey(streamName), group, "0").Err()
	if err != nil && strings.Contains(err.Error(), "BUSYGROUP") {
		return nil
	}
	return err
}

// ReadGroup reads up to count unconsumed messages for a consumer in a group.
func (s *RedisStream) ReadGroup(
	ctx context.Context,
	streamName, group, consumer string,
	count int64,
	block time.Duration,
) ([]Message, error) {
	if s == nil || s.rdb == nil {
		return nil, nil
	}
	streams, err := s.rdb.XReadGroup(ctx, &goredis.XReadGroupArgs{
		Group:    group,
		Consumer: consumer,
		Streams:  []string{StreamKey(streamName), ">"},
		Count:    count,
		Block:    block,
	}).Result()
	if err != nil {
		if err == goredis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var out []Message
	for _, st := range streams {
		for _, m := range st.Messages {
			out = append(out, Message{ID: m.ID, Values: m.Values})
		}
	}
	return out, nil
}

// ReadPending reads unacknowledged pending messages owned by this consumer (for crash recovery).
func (s *RedisStream) ReadPending(
	ctx context.Context,
	streamName, group, consumer string,
	count int64,
) ([]Message, error) {
	if s == nil || s.rdb == nil {
		return nil, nil
	}
	streams, err := s.rdb.XReadGroup(ctx, &goredis.XReadGroupArgs{
		Group:    group,
		Consumer: consumer,
		Streams:  []string{StreamKey(streamName), "0"},
		Count:    count,
	}).Result()
	if err != nil {
		if err == goredis.Nil {
			return nil, nil
		}
		return nil, err
	}

	var out []Message
	for _, st := range streams {
		for _, m := range st.Messages {
			out = append(out, Message{ID: m.ID, Values: m.Values})
		}
	}
	return out, nil
}

// ClaimOrphaned uses XAUTOCLAIM to take over pending messages left idle by crashed workers.
func (s *RedisStream) ClaimOrphaned(
	ctx context.Context,
	streamName, group, consumer string,
	minIdle time.Duration,
	count int64,
) ([]Message, error) {
	if s == nil || s.rdb == nil {
		return nil, nil
	}
	msgs, _, err := s.rdb.XAutoClaim(ctx, &goredis.XAutoClaimArgs{
		Stream:   StreamKey(streamName),
		Group:    group,
		Consumer: consumer,
		MinIdle:  minIdle,
		Start:    "0-0",
		Count:    count,
	}).Result()
	if err != nil {
		if err == goredis.Nil {
			return nil, nil
		}
		return nil, err
	}
	out := make([]Message, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, Message{ID: m.ID, Values: m.Values})
	}
	return out, nil
}

// Ack acknowledges processed message IDs in a consumer group.
func (s *RedisStream) Ack(ctx context.Context, streamName, group string, ids ...string) error {
	if s == nil || s.rdb == nil || len(ids) == 0 {
		return nil
	}
	return s.rdb.XAck(ctx, StreamKey(streamName), group, ids...).Err()
}
