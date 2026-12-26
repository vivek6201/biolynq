package emailworker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/vivek6201/biolynq/internal/adapters/email"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
)

const (
	emailConsumerGroup = "email-workers"
	emailReadCount     = 20
	emailBlockTimeout  = 2 * time.Second
	emailClaimMinIdle  = 30 * time.Second
	emailClaimInterval = 15 * time.Second
)

// EmailWorker consumes asynchronous email jobs from bl:v1:stream:emails
// and delivers them through the configured swappable email.Sender.
type EmailWorker struct {
	consumer     stream.Consumer
	sender       email.Sender
	consumerName string
}

// NewEmailWorker constructs an EmailWorker.
func NewEmailWorker(consumer stream.Consumer, sender email.Sender, consumerName string) *EmailWorker {
	if consumerName == "" {
		consumerName = "email-worker-1"
	}
	return &EmailWorker{
		consumer:     consumer,
		sender:       sender,
		consumerName: consumerName,
	}
}

// Run starts the consumer loop and exits cleanly when ctx is cancelled.
func (w *EmailWorker) Run(ctx context.Context) error {
	if err := w.consumer.EnsureGroup(ctx, stream.EmailStreamName, emailConsumerGroup); err != nil {
		return fmt.Errorf("ensure email consumer group: %w", err)
	}
	slog.Info("email worker started", "stream", stream.StreamKey(stream.EmailStreamName), "group", emailConsumerGroup, "consumer", w.consumerName)

	// Drain any previously delivered pending entries before reading new messages.
	if pending, err := w.consumer.ReadPending(ctx, stream.EmailStreamName, emailConsumerGroup, w.consumerName, emailReadCount); err == nil && len(pending) > 0 {
		w.processMessages(ctx, pending)
	}

	claimTicker := time.NewTicker(emailClaimInterval)
	defer claimTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-claimTicker.C:
			claimed, err := w.consumer.ClaimOrphaned(ctx, stream.EmailStreamName, emailConsumerGroup, w.consumerName, emailClaimMinIdle, emailReadCount)
			if err != nil && !errors.Is(err, context.Canceled) {
				slog.Warn("email worker failed to claim orphaned messages", "error", err)
				continue
			}
			if len(claimed) > 0 {
				w.processMessages(ctx, claimed)
			}
		default:
			msgs, err := w.consumer.ReadGroup(ctx, stream.EmailStreamName, emailConsumerGroup, w.consumerName, emailReadCount, emailBlockTimeout)
			if err != nil {
				if errors.Is(err, context.Canceled) || ctx.Err() != nil {
					return nil
				}
				slog.Warn("email worker read error", "error", err)
				time.Sleep(time.Second)
				continue
			}
			if len(msgs) > 0 {
				w.processMessages(ctx, msgs)
			}
		}
	}
}

func (w *EmailWorker) processMessages(ctx context.Context, msgs []stream.Message) {
	ackIDs := make([]string, 0, len(msgs))
	for _, msg := range msgs {
		raw, _ := msg.Values["payload"].(string)
		if raw == "" {
			slog.Warn("email worker dropping malformed message without payload", "id", msg.ID)
			ackIDs = append(ackIDs, msg.ID)
			continue
		}

		var job stream.EmailJob
		if err := json.Unmarshal([]byte(raw), &job); err != nil {
			slog.Warn("email worker dropping invalid json payload", "id", msg.ID, "error", err)
			ackIDs = append(ackIDs, msg.ID)
			continue
		}

		if err := w.dispatch(ctx, job); err != nil {
			slog.Error("email delivery failed; leaving message pending for retry", "id", msg.ID, "kind", job.Kind, "to", job.To, "error", err)
			continue
		}

		slog.Info("email delivered asynchronously", "id", msg.ID, "kind", job.Kind, "to", job.To)
		ackIDs = append(ackIDs, msg.ID)
	}

	if len(ackIDs) > 0 {
		if err := w.consumer.Ack(ctx, stream.EmailStreamName, emailConsumerGroup, ackIDs...); err != nil {
			slog.Warn("email worker ack failed", "count", len(ackIDs), "error", err)
		}
	}
}

func (w *EmailWorker) dispatch(ctx context.Context, job stream.EmailJob) error {
	switch job.Kind {
	case "otp":
		return w.sender.SendOTP(ctx, job.To, job.Code, job.TTLMinutes)
	case "verify_email":
		return w.sender.SendEmailVerification(ctx, job.To, job.VerifyURL, job.Code, job.TTLMinutes)
	case "welcome":
		return w.sender.SendWelcome(ctx, job.To, job.DisplayName, job.DashboardURL)
	case "password_changed":
		return w.sender.SendPasswordChanged(ctx, job.To, job.DisplayName, job.SettingsURL)
	case "reset_password":
		return w.sender.SendPasswordReset(ctx, job.To, job.ResetURL, job.Code, job.TTLMinutes)
	case "raw":
		return w.sender.Send(ctx, email.Message{
			To:      job.To,
			Subject: job.Subject,
			HTML:    job.HTML,
			Text:    job.Text,
		})
	default:
		return fmt.Errorf("unknown email job kind %q", job.Kind)
	}
}
