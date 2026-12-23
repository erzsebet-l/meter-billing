package meter_readings_processor

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (processor *MeterReadingsProcessor) Handle(ctx context.Context, reading *models.Reading) error {
	return processor.billingService.ProcessReading(ctx, reading)
}
