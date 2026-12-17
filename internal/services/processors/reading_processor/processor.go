package reading_processor

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

type billingService interface {
	ProcessReading(context.Context, models.ReadingEvent) error
}

type Processor struct {
	billingService billingService
}

func New(service billingService) *Processor {
	return &Processor{billingService: service}
}
