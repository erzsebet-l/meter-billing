package bootstrap

import (
	"github.com/erzsebet-l/meter-billing/internal/api/meter_service_api"
	"github.com/erzsebet-l/meter-billing/internal/services/meterService"
)

func InitMeterServiceAPI(service *meterService.Service) *meter_service_api.MeterServiceAPI {
	return meter_service_api.NewMeterServiceAPI(service)
}
