package meterService

import (
	"context"
	"log/slog"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) latestReading(ctx context.Context, meterID string) (*models.Reading, error) {
	reading, err := s.cache.GetLatestReading(ctx, meterID)
	if err != nil {
		slog.Warn("не удалось прочитать последнее показание из Redis, используется PostgreSQL", "идентификатор_счётчика", meterID, "ошибка", err)
	}
	if reading != nil {
		return reading, nil
	}
	reading, err = s.storage.LatestReading(ctx, meterID)
	if err != nil || reading == nil {
		return reading, err
	}
	if err := s.cache.SetLatestReading(ctx, reading); err != nil {
		slog.Warn("не удалось сохранить последнее показание в Redis", "идентификатор_счётчика", meterID, "ошибка", err)
	}
	return reading, nil
}
