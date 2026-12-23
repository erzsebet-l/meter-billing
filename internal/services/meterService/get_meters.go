package meterService

import (
	"context"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (service *MeterService) GetMeters(ctx context.Context) ([]*models.Meter, error) {
	meters, err := service.storage.GetMeters(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список счётчиков: %w", err)
	}
	return meters, nil
}
