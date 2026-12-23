package meterapi

import (
	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter_api"
	meterService "github.com/erzsebet-l/meter-billing/internal/services/meterService"
)

type MeterAPI struct {
	meterpb.UnimplementedMeterServiceServer
	service *meterService.MeterService
}

func NewMeterAPI(service *meterService.MeterService) *MeterAPI {
	return &MeterAPI{
		service: service,
	}
}
