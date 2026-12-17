package bootstrap

import (
	"github.com/erzsebet-l/meter-billing/internal/services/billingService"
	"github.com/erzsebet-l/meter-billing/internal/services/processors/reading_processor"
)

func InitReadingProcessor(service *billingService.Service) *reading_processor.Processor {
	return reading_processor.New(service)
}
