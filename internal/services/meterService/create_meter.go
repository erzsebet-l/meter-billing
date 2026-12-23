package meterService

import (
	"context"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (service *MeterService) CreateMeter(ctx context.Context, meterID string) (*models.Meter, error) {
	meter := &models.Meter{
		ID: meterID,
	}

	if err := service.storage.AddMeter(ctx, meter); err != nil {
		return nil, fmt.Errorf("не удалось создать счётчик: %w", err)
	}

	return meter, nil
}
