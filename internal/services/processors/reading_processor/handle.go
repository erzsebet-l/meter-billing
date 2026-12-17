package reading_processor

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (p *Processor) Handle(ctx context.Context, event models.ReadingEvent) error {
	return p.billingService.ProcessReading(ctx, event)
}
