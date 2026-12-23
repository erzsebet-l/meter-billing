package billingService

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/redis/go-redis/v9"
)

func (service *BillingService) CalculateNow(ctx context.Context, reading *models.Reading) (float64, error) {
	if !reading.HasPrevious {
		return 0, nil
	}
	difference := reading.Value - reading.PreviousValue
	if difference < 0 {
		return 0, fmt.Errorf("текущее показание меньше предыдущего")
	}
	tariff, err := service.getTariff(ctx, reading.MeterID)
	if err != nil {
		return 0, err
	}

	return difference * tariff, nil
}

func (service *BillingService) getTariff(ctx context.Context, meterID string) (float64, error) {
	cacheKey := "billing:tariff:" + meterID
	value, err := service.cache.Get(ctx, cacheKey)
	if err == nil {
		tariff, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0, fmt.Errorf("неверный формат тарифа в Redis: %w", err)
		}
		return tariff, nil
	}

	if !errors.Is(err, redis.Nil) {
		return 0, fmt.Errorf("не удалось получить тариф из Redis: %w", err)
	}

	tariff, err := service.storage.GetLatestTariff(ctx, meterID)
	if err != nil {
		return 0, fmt.Errorf("не удалось получить последний тариф: %w", err)
	}

	value = strconv.FormatFloat(tariff.Value, 'f', -1, 64)
	if err := service.cache.Set(ctx, cacheKey, value); err != nil {
		return 0, fmt.Errorf("не удалось сохранить тариф в Redis: %w", err)
	}

	return tariff.Value, nil
}
