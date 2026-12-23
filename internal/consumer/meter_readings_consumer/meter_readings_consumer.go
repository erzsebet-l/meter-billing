package meter_readings_consumer

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

type meterReadingsProcessor interface {
	Handle(ctx context.Context, reading *models.Reading) error
}

type MeterReadingsConsumer struct {
	processor   meterReadingsProcessor
	kafkaBroker []string
	topicName   string
}

func NewMeterReadingsConsumer(processor meterReadingsProcessor, kafkaBroker []string, topicName string) *MeterReadingsConsumer {
	return &MeterReadingsConsumer{
		processor:   processor,
		kafkaBroker: kafkaBroker,
		topicName:   topicName,
	}
}
