package meterService

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) SubmitReading(ctx context.Context, meterID string, value float64) (*models.Reading, error) {
	meterID = strings.TrimSpace(meterID)
	if meterID == "" || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return nil, fmt.Errorf("%w: нужен идентификатор счётчика, показание не может быть отрицательным", ErrInvalid)
	}
	if _, err := s.GetMeter(ctx, meterID); err != nil {
		return nil, err
	}
	previous, err := s.latestReading(ctx, meterID)
	if err != nil {
		return nil, err
	}
	if previous != nil && value < previous.Value {
		return nil, fmt.Errorf("%w: новое показание меньше предыдущего", ErrInvalid)
	}
	reading, err := s.storage.SaveReading(ctx, meterID, value)
	if err != nil {
		return nil, err
	}
	event := models.ReadingEvent{ReadingID: reading.ID, MeterID: meterID, Current: value, RecordedAt: reading.RecordedAt}
	if previous != nil {
		event.Previous = previous.Value
		event.HasPrevious = true
		reading.Previous = previous.Value
		reading.HasPrevious = true
	}
	if err := s.publisher.Produce(ctx, event); err != nil {
		return nil, err
	}
	if err := s.cache.SetLatestReading(ctx, reading); err != nil {
		slog.Warn("не удалось сохранить последнее показание в Redis", "идентификатор_счётчика", meterID, "ошибка", err)
	}
	return reading, nil
}
