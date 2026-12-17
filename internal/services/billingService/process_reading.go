package billingService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) ProcessReading(ctx context.Context, event models.ReadingEvent) error {
	if !event.HasPrevious {
		return nil
	}
	rate, amount, err := s.CalculateCost(ctx, event.MeterID, event.Previous, event.Current)
	if err != nil {
		return err
	}
	_, err = s.storage.SaveCalculation(ctx, models.Calculation{
		MeterID: event.MeterID, Previous: event.Previous, Current: event.Current,
		Rate: rate, Amount: amount,
	}, event.ReadingID)
	return err
}
