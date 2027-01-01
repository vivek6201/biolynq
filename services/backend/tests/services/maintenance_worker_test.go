package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/email"
	authrepo "github.com/vivek6201/biolynq/internal/repository/auth"
	"github.com/vivek6201/biolynq/internal/services/maintenance"
)

type stubUnverifiedRepo struct {
	gotCutoff time.Time
	res       *authrepo.SuspendedUnverifiedResult
}

func (s *stubUnverifiedRepo) SuspendUnverifiedBefore(_ context.Context, cutoff, _ time.Time) (*authrepo.SuspendedUnverifiedResult, error) {
	s.gotCutoff = cutoff
	return s.res, nil
}

type recordingEmailSender struct {
	sent []email.Message
}

func (r *recordingEmailSender) Send(_ context.Context, msg email.Message) error {
	r.sent = append(r.sent, msg)
	return nil
}
func (r *recordingEmailSender) SendOTP(context.Context, string, string, int) error { return nil }
func (r *recordingEmailSender) SendEmailVerification(context.Context, string, string, string, int) error {
	return nil
}
func (r *recordingEmailSender) SendWelcome(context.Context, string, string, string) error { return nil }
func (r *recordingEmailSender) SendPasswordChanged(context.Context, string, string, string) error {
	return nil
}
func (r *recordingEmailSender) SendPasswordReset(context.Context, string, string, string, int) error {
	return nil
}

func TestDisableUnverifiedAccountsTask(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	expectedCutoff := now.Add(-12 * time.Hour)

	repo := &stubUnverifiedRepo{
		res: &authrepo.SuspendedUnverifiedResult{
			Users: []authrepo.SuspendedUser{
				{ID: uuid.New(), Email: "late@example.com"},
			},
			RevokedTokenHashes: []string{"hash-1"},
		},
	}
	mailer := &recordingEmailSender{}

	task := maintenance.DisableUnverifiedAccountsTask(repo, nil, mailer)
	if task.Name != "disable_unverified_accounts" {
		t.Fatalf("unexpected task name %q", task.Name)
	}
	if err := task.Run(context.Background(), now); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if !repo.gotCutoff.Equal(expectedCutoff) {
		t.Fatalf("expected cutoff %v, got %v", expectedCutoff, repo.gotCutoff)
	}
	if len(mailer.sent) != 1 || mailer.sent[0].To != "late@example.com" {
		t.Fatalf("expected 1 suspension email to late@example.com, got %+v", mailer.sent)
	}
}
