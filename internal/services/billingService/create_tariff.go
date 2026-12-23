package billingService

import (
	"context"
	"fmt"
	"strconv"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (service *BillingService) CreateTariff(ctx context.Context, meterID string, value float64) (*models.Tariff, error) {
	if value < 0 {
		return nil, fmt.Errorf("тариф не может быть отрицательным")
	}

	tariff := &models.Tariff{
		MeterID: meterID,
		Value:   value,
	}

	if err := service.storage.AddTariff(ctx, tariff); err != nil {
		return nil, fmt.Errorf("не удалось сохранить тариф: %w", err)
	}
	cacheKey := "billing:tariff:" + meterID
	cacheValue := strconv.FormatFloat(tariff.Value, 'f', -1, 64)
	if err := service.cache.Set(ctx, cacheKey, cacheValue); err != nil {
		return nil, fmt.Errorf("не удалось обновить тариф в Redis: %w", err)
	}

	return tariff, nil
}
