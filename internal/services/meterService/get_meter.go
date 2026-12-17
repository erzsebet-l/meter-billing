package meterService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) GetMeter(ctx context.Context, meterID string) (*models.Meter, error) {
	meter, err := s.storage.GetMeter(ctx, meterID)
	if err != nil {
		return nil, err
	}
	if meter == nil {
		return nil, ErrNotFound
	}
	return meter, nil
}
