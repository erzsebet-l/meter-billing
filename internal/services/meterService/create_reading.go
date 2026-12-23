package meterService

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

func (service *MeterService) CreateReading(ctx context.Context, meterID string, value float64) (*models.Reading, float64, error) {
	if value < 0 {
		return nil, 0, fmt.Errorf("показание не может быть отрицательным")
	}

	previousReading, err := service.getPreviousReading(ctx, meterID)
	if err != nil {
		return nil, 0, err
	}

	reading := &models.Reading{
		MeterID: meterID,
		Value:   value,
	}

	if previousReading != nil {
		if value < previousReading.Value {
			return nil, 0, fmt.Errorf("новое показание меньше предыдущего")
		}

		reading.PreviousValue = previousReading.Value
		reading.HasPrevious = true
	}

	if err := service.storage.AddReading(ctx, reading); err != nil {
		return nil, 0, fmt.Errorf("не удалось сохранить показание: %w", err)
	}

	cacheKey := "meter:last-reading:" + meterID
	cacheValue := strconv.FormatFloat(reading.Value, 'f', -1, 64)
	if err := service.cache.Set(ctx, cacheKey, cacheValue); err != nil {
		return nil, 0, fmt.Errorf("не удалось обновить показание в Redis: %w", err)
	}

	estimatedAmount, err := service.billingClient.CalculateNow(ctx, reading)
	if err != nil {
		return nil, 0, fmt.Errorf("не удалось получить предварительный расчёт от billing: %w", err)
	}
	reading.Amount = estimatedAmount

	if err := service.producer.PublishReading(ctx, reading); err != nil {
		return nil, 0, fmt.Errorf("не удалось отправить показание в Kafka: %w", err)
	}

	return reading, estimatedAmount, nil
}

func (service *MeterService) getPreviousReading(ctx context.Context, meterID string) (*models.Reading, error) {
	cacheKey := "meter:last-reading:" + meterID
	cachedValue, err := service.cache.Get(ctx, cacheKey)
	if err == nil {
		previousValue, parseErr := strconv.ParseFloat(cachedValue, 64)
		if parseErr == nil {
			return &models.Reading{Value: previousValue}, nil
		}
	}

	previousReading, err := service.storage.GetLastReading(ctx, meterID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить предыдущее показание: %w", err)
	}

	_ = redis.Nil
	return previousReading, nil
}
