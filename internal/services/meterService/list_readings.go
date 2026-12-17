package meterService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) ListReadings(ctx context.Context, meterID string) ([]*models.Reading, error) {
	if _, err := s.GetMeter(ctx, meterID); err != nil {
		return nil, err
	}
	return s.storage.ListReadings(ctx, meterID)
}
