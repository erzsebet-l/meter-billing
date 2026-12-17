package meter_service_api

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter"
)

type meterService interface {
	RegisterMeter(context.Context, string) (*models.Meter, error)
	GetMeter(context.Context, string) (*models.Meter, error)
	SubmitReading(context.Context, string, float64) (*models.Reading, error)
	ListReadings(context.Context, string) ([]*models.Reading, error)
	CalculateCostNow(context.Context, string, float64) (*billingpb.CalculateCostResponse, float64, error)
}

type MeterServiceAPI struct {
	meterpb.UnimplementedMeterServiceServer
	meterService meterService
}

func NewMeterServiceAPI(service meterService) *MeterServiceAPI {
	return &MeterServiceAPI{meterService: service}
}
