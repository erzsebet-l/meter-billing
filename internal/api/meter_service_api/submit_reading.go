package meter_service_api

import (
	"context"

	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (a *MeterServiceAPI) SubmitReading(ctx context.Context, req *meterpb.SubmitReadingRequest) (*meterpb.Reading, error) {
	reading, err := a.meterService.SubmitReading(ctx, req.MeterId, req.Value)
	if err != nil {
		return nil, meterError(err)
	}
	return &meterpb.Reading{Id: reading.ID, MeterId: reading.MeterID, Value: reading.Value,
		RecordedAt: timestamppb.New(reading.RecordedAt), PreviousValue: reading.Previous, HasPrevious: reading.HasPrevious}, nil
}
