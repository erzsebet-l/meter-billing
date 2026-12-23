package billingService

import (
	"context"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (service *BillingService) ProcessReading(ctx context.Context, reading *models.Reading) error {
	if !reading.HasPrevious {
		return nil
	}

	difference := reading.Value - reading.PreviousValue
	if difference < 0 {
		return fmt.Errorf("текущее показание меньше предыдущего")
	}

	tariff, err := service.getTariff(ctx, reading.MeterID)
	if err != nil {
		return err
	}

	bill := &models.Bill{
		ReadingID:  reading.ID,
		MeterID:    reading.MeterID,
		Difference: difference,
		Tariff:     tariff,
		Amount:     difference * tariff,
	}

	if err := service.storage.AddBill(ctx, bill); err != nil {
		return fmt.Errorf("не удалось сохранить начисление: %w", err)
	}

	return nil
}
