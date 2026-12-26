package stream

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AuditJob represents a single asynchronous admin audit log write queued on bl:v1:stream:audit_logs.
type AuditJob struct {
	AdminID    uuid.UUID       `json:"admin_id"`
	AdminEmail string          `json:"admin_email"`
	Action     string          `json:"action"`
	TargetType string          `json:"target_type"`
	TargetID   string          `json:"target_id"`
	Metadata   json.RawMessage `json:"metadata"`
	IPAddress  string          `json:"ip_address"`
	CreatedAt  time.Time       `json:"created_at"`
}

// AuditPublisher enqueues admin audit log entries onto the configured stream.
type AuditPublisher interface {
	PublishAuditJob(ctx context.Context, job AuditJob) error
}

type redisAuditPublisher struct {
	pub Publisher
}

// NewAuditPublisher wraps a generic stream Publisher for asynchronous audit log jobs.
func NewAuditPublisher(pub Publisher) AuditPublisher {
	if pub == nil {
		return nil
	}
	return &redisAuditPublisher{pub: pub}
}

func (p *redisAuditPublisher) PublishAuditJob(ctx context.Context, job AuditJob) error {
	_, err := p.pub.PublishJSON(ctx, AuditStreamName, job)
	return err
}
