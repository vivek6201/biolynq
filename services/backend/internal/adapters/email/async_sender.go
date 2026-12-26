package email

import (
	"context"

	"github.com/vivek6201/biolynq/internal/adapters/stream"
)

// AsyncSender implements Sender by enqueuing email jobs onto a Redis Stream
// so HTTP endpoints return immediately while cmd/worker handles delivery.
type AsyncSender struct {
	publisher stream.EmailPublisher
}

// NewAsyncSender constructs a non-blocking email Sender backed by a stream publisher.
func NewAsyncSender(publisher stream.EmailPublisher) *AsyncSender {
	return &AsyncSender{publisher: publisher}
}

func (s *AsyncSender) Send(ctx context.Context, msg Message) error {
	return s.publisher.PublishEmailJob(ctx, stream.EmailJob{
		Kind:    "raw",
		To:      msg.To,
		Subject: msg.Subject,
		HTML:    msg.HTML,
		Text:    msg.Text,
	})
}

func (s *AsyncSender) SendOTP(ctx context.Context, to, code string, ttlMinutes int) error {
	return s.publisher.PublishEmailJob(ctx, stream.EmailJob{
		Kind:       "otp",
		To:         to,
		Code:       code,
		TTLMinutes: ttlMinutes,
	})
}

func (s *AsyncSender) SendEmailVerification(ctx context.Context, to, verifyURL, code string, ttlMinutes int) error {
	return s.publisher.PublishEmailJob(ctx, stream.EmailJob{
		Kind:       "verify_email",
		To:         to,
		VerifyURL:  verifyURL,
		Code:       code,
		TTLMinutes: ttlMinutes,
	})
}

func (s *AsyncSender) SendWelcome(ctx context.Context, to, displayName, dashboardURL string) error {
	return s.publisher.PublishEmailJob(ctx, stream.EmailJob{
		Kind:         "welcome",
		To:           to,
		DisplayName:  displayName,
		DashboardURL: dashboardURL,
	})
}

func (s *AsyncSender) SendPasswordChanged(ctx context.Context, to, displayName, settingsURL string) error {
	return s.publisher.PublishEmailJob(ctx, stream.EmailJob{
		Kind:        "password_changed",
		To:          to,
		DisplayName: displayName,
		SettingsURL: settingsURL,
	})
}

func (s *AsyncSender) SendPasswordReset(ctx context.Context, to, resetURL, code string, ttlMinutes int) error {
	return s.publisher.PublishEmailJob(ctx, stream.EmailJob{
		Kind:       "reset_password",
		To:         to,
		ResetURL:   resetURL,
		Code:       code,
		TTLMinutes: ttlMinutes,
	})
}
