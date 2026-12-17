package billingService

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) SetTariff(ctx context.Context, meterID string, rate float64) (*models.Tariff, error) {
	meterID = strings.TrimSpace(meterID)
	if meterID == "" || math.IsNaN(rate) || math.IsInf(rate, 0) || rate < 0 {
		return nil, fmt.Errorf("%w: нужен идентификатор счётчика, тариф не может быть отрицательным", ErrInvalid)
	}
	tariff := models.Tariff{MeterID: meterID, Rate: rate}
	if err := s.storage.SaveTariff(ctx, tariff); err != nil {
		return nil, err
	}
	if err := s.cache.SetTariff(ctx, meterID, rate); err != nil {
		slog.Warn("тариф сохранён в PostgreSQL, но не попал в Redis", "идентификатор_счётчика", meterID, "ошибка", err)
	}
	return &tariff, nil
}
