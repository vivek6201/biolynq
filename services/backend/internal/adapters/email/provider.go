package email

import (
	"context"
	"fmt"
	"strings"
)

// Message represents a provider-agnostic transactional email payload.
type Message struct {
	To      string
	Subject string
	HTML    string
	Text    string
}

// Provider is the low-level transport contract implemented by every email backend
// (Resend, AWS SES, Postmark, SMTP, or the local log fallback).
type Provider interface {
	Send(ctx context.Context, msg Message) error
}

// Config selects and configures the active email provider.
type Config struct {
	Provider string // "resend" | "log"
	From     string
	APIKey   string
}

// NewProvider returns the configured email Provider implementation.
// Swapping providers only requires setting EMAIL_PROVIDER and credentials.
func NewProvider(cfg Config) (Provider, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider == "" {
		if strings.TrimSpace(cfg.APIKey) != "" {
			provider = "resend"
		} else {
			provider = "log"
		}
	}

	switch provider {
	case "resend":
		if strings.TrimSpace(cfg.APIKey) == "" {
			return nil, fmt.Errorf("email provider %q requires RESEND_API_KEY", provider)
		}
		return NewResendProvider(cfg.APIKey, cfg.From), nil
	case "log":
		return NewLogProvider(), nil
	default:
		return nil, fmt.Errorf("unsupported email provider %q", provider)
	}
}
