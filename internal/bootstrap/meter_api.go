package bootstrap

import (
	meterapi "github.com/erzsebet-l/meter-billing/internal/api/meter_api"
	meterService "github.com/erzsebet-l/meter-billing/internal/services/meterService"
)

func InitMeterServiceAPI(service *meterService.MeterService) *meterapi.MeterAPI {
	return meterapi.NewMeterAPI(service)
}
