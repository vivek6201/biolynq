package email_test

import (
	"context"
	"testing"

	"github.com/vivek6201/biolynq/internal/adapters/email"
	"github.com/vivek6201/biolynq/internal/adapters/stream"
)

type captureEmailPublisher struct {
	jobs []stream.EmailJob
}

func (c *captureEmailPublisher) PublishEmailJob(_ context.Context, job stream.EmailJob) error {
	c.jobs = append(c.jobs, job)
	return nil
}

func TestNewProvider(t *testing.T) {
	// Defaults to log when no API key is configured
	p, err := email.NewProvider(email.Config{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := p.Send(context.Background(), email.Message{To: "a@b.com", Subject: "hi"}); err != nil {
		t.Fatalf("log provider Send failed: %v", err)
	}

	// Explicit resend without API key fails
	if _, err := email.NewProvider(email.Config{Provider: "resend"}); err == nil {
		t.Fatalf("expected error when resend has no API key")
	}

	// Explicit resend with API key succeeds
	if _, err := email.NewProvider(email.Config{Provider: "resend", APIKey: "re_test_123"}); err != nil {
		t.Fatalf("unexpected error creating resend provider: %v", err)
	}

	// Unsupported provider fails
	if _, err := email.NewProvider(email.Config{Provider: "smtp"}); err == nil {
		t.Fatalf("expected error for unsupported provider")
	}
}

func TestAsyncSenderPublishesExpectedJobs(t *testing.T) {
	pub := &captureEmailPublisher{}
	sender := email.NewAsyncSender(pub)
	ctx := context.Background()

	if err := sender.Send(ctx, email.Message{To: "u@ex.com", Subject: "S", HTML: "<p>H</p>", Text: "T"}); err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if err := sender.SendOTP(ctx, "u@ex.com", "123456", 10); err != nil {
		t.Fatalf("SendOTP failed: %v", err)
	}
	if err := sender.SendEmailVerification(ctx, "u@ex.com", "https://biolynq.in/verify", "654321", 15); err != nil {
		t.Fatalf("SendEmailVerification failed: %v", err)
	}
	if err := sender.SendWelcome(ctx, "u@ex.com", "Vivek", "https://biolynq.in/dashboard"); err != nil {
		t.Fatalf("SendWelcome failed: %v", err)
	}
	if err := sender.SendPasswordChanged(ctx, "u@ex.com", "Vivek", "https://biolynq.in/dashboard/settings"); err != nil {
		t.Fatalf("SendPasswordChanged failed: %v", err)
	}
	if err := sender.SendPasswordReset(ctx, "u@ex.com", "https://biolynq.in/reset", "999999", 20); err != nil {
		t.Fatalf("SendPasswordReset failed: %v", err)
	}

	if len(pub.jobs) != 6 {
		t.Fatalf("expected 6 published jobs, got %d", len(pub.jobs))
	}
	wantKinds := []string{"raw", "otp", "verify_email", "welcome", "password_changed", "reset_password"}
	for i, kind := range wantKinds {
		if pub.jobs[i].Kind != kind {
			t.Fatalf("job[%d] kind = %q, want %q", i, pub.jobs[i].Kind, kind)
		}
	}
}
