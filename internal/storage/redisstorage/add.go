package redisstorage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Storage) SetLatestReading(ctx context.Context, reading *models.Reading) error {
	data, err := json.Marshal(reading)
	if err != nil {
		return fmt.Errorf("не удалось сериализовать показание: %w", err)
	}
	if err := s.client.Set(ctx, "meter:latest:"+reading.MeterID, data, 0).Err(); err != nil {
		return fmt.Errorf("не удалось сохранить последнее показание в Redis: %w", err)
	}
	return nil
}

func (s *Storage) SetTariff(ctx context.Context, meterID string, rate float64) error {
	if err := s.client.Set(ctx, "billing:tariff:"+meterID, rate, 0).Err(); err != nil {
		return fmt.Errorf("не удалось сохранить тариф в Redis: %w", err)
	}
	return nil
}
