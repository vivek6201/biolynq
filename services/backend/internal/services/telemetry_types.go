package services

import (
	"context"

	"github.com/vivek6201/biolynq/internal/models"
)

// ClickEventPublisher publishes batches of raw click events to an async ingestion stream.
type ClickEventPublisher interface {
	PublishClickBatch(ctx context.Context, events []models.RawClickEvent) error
}
