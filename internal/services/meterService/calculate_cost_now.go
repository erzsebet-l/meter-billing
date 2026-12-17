package meterService

import (
	"context"
	"fmt"
	"math"

	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
)

func (s *Service) CalculateCostNow(ctx context.Context, meterID string, current float64) (*billingpb.CalculateCostResponse, float64, error) {
	if _, err := s.GetMeter(ctx, meterID); err != nil {
		return nil, 0, err
	}
	if math.IsNaN(current) || math.IsInf(current, 0) || current < 0 {
		return nil, 0, fmt.Errorf("%w: текущее показание не может быть отрицательным", ErrInvalid)
	}
	previous, err := s.latestReading(ctx, meterID)
	if err != nil {
		return nil, 0, err
	}
	if previous == nil {
		return nil, 0, ErrNoPrevious
	}
	if current < previous.Value {
		return nil, 0, fmt.Errorf("%w: текущее показание меньше предыдущего", ErrInvalid)
	}
	result, err := s.billing.CalculateCost(ctx, &billingpb.CalculateCostRequest{
		MeterId: meterID, PreviousValue: previous.Value, CurrentValue: current,
	})
	return result, previous.Value, err
}
