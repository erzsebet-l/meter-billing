package redisstorage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/redis/go-redis/v9"
)

func (s *Storage) GetLatestReading(ctx context.Context, meterID string) (*models.Reading, error) {
	data, err := s.client.Get(ctx, "meter:latest:"+meterID).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать последнее показание из Redis: %w", err)
	}
	var reading models.Reading
	if err := json.Unmarshal(data, &reading); err != nil {
		return nil, fmt.Errorf("не удалось разобрать показание из кэша: %w", err)
	}
	return &reading, nil
}

func (s *Storage) GetTariff(ctx context.Context, meterID string) (*float64, error) {
	rate, err := s.client.Get(ctx, "billing:tariff:"+meterID).Float64()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать тариф из Redis: %w", err)
	}
	return &rate, nil
}
