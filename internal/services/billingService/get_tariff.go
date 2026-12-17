package billingService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) GetTariff(ctx context.Context, meterID string) (*models.Tariff, error) {
	if cached, err := s.cache.GetTariff(ctx, meterID); err == nil && cached != nil {
		return &models.Tariff{MeterID: meterID, Rate: *cached}, nil
	}
	tariff, err := s.storage.GetTariff(ctx, meterID)
	if err != nil {
		return nil, err
	}
	if tariff == nil {
		return nil, ErrNotFound
	}
	_ = s.cache.SetTariff(ctx, meterID, tariff.Rate)
	return tariff, nil
}
