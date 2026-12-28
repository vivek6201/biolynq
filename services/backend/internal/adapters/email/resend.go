package email

import (
	"context"
	"fmt"
	"strings"

	"github.com/resend/resend-go/v2"
)

// ResendProvider implements Provider using the Resend API.
type ResendProvider struct {
	client *resend.Client
	from   string
}

// NewResendProvider constructs a Resend-backed Provider.
func NewResendProvider(apiKey, from string) *ResendProvider {
	if strings.TrimSpace(from) == "" {
		from = "BioLynq <onboarding@resend.dev>"
	}
	return &ResendProvider{
		client: resend.NewClient(apiKey),
		from:   from,
	}
}

func (p *ResendProvider) Send(ctx context.Context, msg Message) error {
	from := strings.TrimSpace(msg.From)
	if from == "" {
		from = p.from
	}
	params := &resend.SendEmailRequest{
		From:    from,
		To:      []string{msg.To},
		Subject: msg.Subject,
		Html:    msg.HTML,
		Text:    msg.Text,
	}
	if _, err := p.client.Emails.SendWithContext(ctx, params); err != nil {
		return fmt.Errorf("resend send failed: %w", err)
	}
	return nil
}
