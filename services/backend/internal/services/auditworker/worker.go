package auditworker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/stream"
	"github.com/vivek6201/biolynq/internal/models"
	adminrepo "github.com/vivek6201/biolynq/internal/repository/admin"
)

const (
	auditConsumerGroup = "audit-workers"
	auditReadCount     = 50
	auditBlockTimeout  = 2 * time.Second
	auditClaimMinIdle  = 30 * time.Second
	auditClaimInterval = 15 * time.Second
)

// AuditWorker consumes asynchronous admin audit log jobs from bl:v1:stream:audit_logs
// and persists them into admin_audit_logs in Postgres.
type AuditWorker struct {
	consumer     stream.Consumer
	repo         adminrepo.ConsoleRepository
	consumerName string
}

// NewAuditWorker constructs an AuditWorker.
func NewAuditWorker(consumer stream.Consumer, repo adminrepo.ConsoleRepository, consumerName string) *AuditWorker {
	if consumerName == "" {
		consumerName = "audit-worker-1"
	}
	return &AuditWorker{
		consumer:     consumer,
		repo:         repo,
		consumerName: consumerName,
	}
}

// Run starts the consumer loop and exits cleanly when ctx is cancelled.
func (w *AuditWorker) Run(ctx context.Context) error {
	if err := w.consumer.EnsureGroup(ctx, stream.AuditStreamName, auditConsumerGroup); err != nil {
		return fmt.Errorf("ensure audit consumer group: %w", err)
	}
	slog.Info("audit worker started", "stream", stream.StreamKey(stream.AuditStreamName), "group", auditConsumerGroup, "consumer", w.consumerName)

	if pending, err := w.consumer.ReadPending(ctx, stream.AuditStreamName, auditConsumerGroup, w.consumerName, auditReadCount); err == nil && len(pending) > 0 {
		w.processMessages(ctx, pending)
	}

	claimTicker := time.NewTicker(auditClaimInterval)
	defer claimTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-claimTicker.C:
			claimed, err := w.consumer.ClaimOrphaned(ctx, stream.AuditStreamName, auditConsumerGroup, w.consumerName, auditClaimMinIdle, auditReadCount)
			if err != nil && !errors.Is(err, context.Canceled) {
				slog.Warn("audit worker failed to claim orphaned messages", "error", err)
				continue
			}
			if len(claimed) > 0 {
				w.processMessages(ctx, claimed)
			}
		default:
			msgs, err := w.consumer.ReadGroup(ctx, stream.AuditStreamName, auditConsumerGroup, w.consumerName, auditReadCount, auditBlockTimeout)
			if err != nil {
				if errors.Is(err, context.Canceled) || ctx.Err() != nil {
					return nil
				}
				slog.Warn("audit worker read error", "error", err)
				time.Sleep(time.Second)
				continue
			}
			if len(msgs) > 0 {
				w.processMessages(ctx, msgs)
			}
		}
	}
}

func (w *AuditWorker) processMessages(ctx context.Context, msgs []stream.Message) {
	ackIDs := make([]string, 0, len(msgs))
	for _, msg := range msgs {
		raw, _ := msg.Values["payload"].(string)
		if raw == "" {
			slog.Warn("audit worker dropping malformed message without payload", "id", msg.ID)
			ackIDs = append(ackIDs, msg.ID)
			continue
		}

		var job stream.AuditJob
		if err := json.Unmarshal([]byte(raw), &job); err != nil {
			slog.Warn("audit worker dropping invalid json payload", "id", msg.ID, "error", err)
			ackIDs = append(ackIDs, msg.ID)
			continue
		}

		meta := job.Metadata
		if len(meta) == 0 {
			meta = json.RawMessage("{}")
		}
		createdAt := job.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now().UTC()
		}

		entry := &models.AdminAuditLog{
			AdminID:    job.AdminID,
			AdminEmail: job.AdminEmail,
			Action:     job.Action,
			TargetType: job.TargetType,
			TargetID:   job.TargetID,
			Metadata:   meta,
			IPAddress:  job.IPAddress,
			CreatedAt:  createdAt,
		}
		if err := w.repo.CreateAuditLog(ctx, entry); err != nil {
			slog.Error("audit log write failed; leaving message pending for retry", "id", msg.ID, "action", job.Action, "error", err)
			continue
		}

		ackIDs = append(ackIDs, msg.ID)
	}

	if len(ackIDs) > 0 {
		if err := w.consumer.Ack(ctx, stream.AuditStreamName, auditConsumerGroup, ackIDs...); err != nil {
			slog.Warn("audit worker ack failed", "count", len(ackIDs), "error", err)
		}
	}
}
