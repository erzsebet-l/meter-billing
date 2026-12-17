package billingService

import (
	"context"
	"fmt"
	"math"
)

func (s *Service) CalculateCost(ctx context.Context, meterID string, previous, current float64) (float64, float64, error) {
	if math.IsNaN(previous) || math.IsInf(previous, 0) || math.IsNaN(current) || math.IsInf(current, 0) || previous < 0 || current < previous {
		return 0, 0, fmt.Errorf("%w: текущее показание должно быть не меньше предыдущего", ErrInvalid)
	}
	tariff, err := s.GetTariff(ctx, meterID)
	if err != nil {
		return 0, 0, err
	}
	return tariff.Rate, (current - previous) * tariff.Rate, nil
}
