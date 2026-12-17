package meterService

import (
	"context"
	"fmt"
	"strings"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Service) RegisterMeter(ctx context.Context, meterID string) (*models.Meter, error) {
	meterID = strings.TrimSpace(meterID)
	if meterID == "" {
		return nil, fmt.Errorf("%w: нужен идентификатор счётчика", ErrInvalid)
	}
	return s.storage.RegisterMeter(ctx, meterID)
}
