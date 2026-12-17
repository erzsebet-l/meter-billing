package reading_consumer

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

type processor interface {
	Handle(context.Context, models.ReadingEvent) error
}

type Consumer struct {
	brokers   []string
	topic     string
	groupID   string
	processor processor
}

func New(brokers []string, topic, groupID string, processor processor) *Consumer {
	return &Consumer{brokers: brokers, topic: topic, groupID: groupID, processor: processor}
}
