package billingService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) LatestCalculation(ctx context.Context, meterID string) (*models.Calculation, error) {
	calculation, err := s.storage.LatestCalculation(ctx, meterID)
	if err != nil {
		return nil, err
	}
	if calculation == nil {
		return nil, ErrNotFound
	}
	return calculation, nil
}
