package meterService

import (
	"context"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (service *MeterService) GetReadings(ctx context.Context, meterID string) ([]*models.Reading, error) {
	readings, err := service.storage.GetReadings(ctx, meterID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить показания счётчика: %w", err)
	}
	return readings, nil
}
