package stream

import "context"

// EmailJob represents a single asynchronous email delivery task queued on bl:v1:stream:emails.
type EmailJob struct {
	Kind         string `json:"kind"` // "raw" | "otp" | "verify_email" | "welcome" | "password_changed" | "reset_password"
	To           string `json:"to"`
	Subject      string `json:"subject,omitempty"`
	HTML         string `json:"html,omitempty"`
	Text         string `json:"text,omitempty"`
	Code         string `json:"code,omitempty"`
	VerifyURL    string `json:"verify_url,omitempty"`
	ResetURL     string `json:"reset_url,omitempty"`
	TTLMinutes   int    `json:"ttl_minutes,omitempty"`
	DisplayName  string `json:"display_name,omitempty"`
	DashboardURL string `json:"dashboard_url,omitempty"`
	SettingsURL  string `json:"settings_url,omitempty"`
}

// EmailPublisher enqueues email delivery jobs onto the configured stream.
type EmailPublisher interface {
	PublishEmailJob(ctx context.Context, job EmailJob) error
}

type redisEmailPublisher struct {
	pub Publisher
}

// NewEmailPublisher wraps a generic stream Publisher for asynchronous email jobs.
func NewEmailPublisher(pub Publisher) EmailPublisher {
	if pub == nil {
		return nil
	}
	return &redisEmailPublisher{pub: pub}
}

func (p *redisEmailPublisher) PublishEmailJob(ctx context.Context, job EmailJob) error {
	_, err := p.pub.PublishJSON(ctx, EmailStreamName, job)
	return err
}
