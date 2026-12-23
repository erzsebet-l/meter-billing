package meter_readings_processor

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

type billingService interface {
	ProcessReading(ctx context.Context, reading *models.Reading) error
}

type MeterReadingsProcessor struct {
	billingService billingService
}

func NewMeterReadingsProcessor(billingService billingService) *MeterReadingsProcessor {
	return &MeterReadingsProcessor{
		billingService: billingService,
	}
}
