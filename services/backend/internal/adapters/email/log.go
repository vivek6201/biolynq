package email

import (
	"context"
	"log/slog"
)

// LogProvider is a development fallback Provider that logs emails instead of sending them.
type LogProvider struct{}

// NewLogProvider constructs a local development LogProvider.
func NewLogProvider() *LogProvider {
	return &LogProvider{}
}

func (p *LogProvider) Send(_ context.Context, msg Message) error {
	slog.Info("email sent (log provider)", "to", msg.To, "subject", msg.Subject)
	return nil
}
