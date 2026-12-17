package meter_service_api

import (
	"context"

	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (a *MeterServiceAPI) RegisterMeter(ctx context.Context, req *meterpb.RegisterMeterRequest) (*meterpb.Meter, error) {
	meter, err := a.meterService.RegisterMeter(ctx, req.MeterId)
	if err != nil {
		return nil, meterError(err)
	}
	return &meterpb.Meter{MeterId: meter.ID, CreatedAt: timestamppb.New(meter.CreatedAt)}, nil
}
