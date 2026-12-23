package bootstrap

import (
	billingService "github.com/erzsebet-l/meter-billing/internal/services/billingService"
	meterReadingsProcessor "github.com/erzsebet-l/meter-billing/internal/services/processors/meter_readings_processor"
)

func InitMeterReadingsProcessor(service *billingService.BillingService) *meterReadingsProcessor.MeterReadingsProcessor {
	return meterReadingsProcessor.NewMeterReadingsProcessor(service)
}
