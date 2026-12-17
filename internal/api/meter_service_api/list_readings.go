package meter_service_api

import (
	"context"

	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (a *MeterServiceAPI) ListReadings(ctx context.Context, req *meterpb.ListReadingsRequest) (*meterpb.ListReadingsResponse, error) {
	readings, err := a.meterService.ListReadings(ctx, req.MeterId)
	if err != nil {
		return nil, meterError(err)
	}
	response := &meterpb.ListReadingsResponse{Readings: make([]*meterpb.Reading, 0, len(readings))}
	for _, reading := range readings {
		response.Readings = append(response.Readings, &meterpb.Reading{Id: reading.ID, MeterId: reading.MeterID,
			Value: reading.Value, RecordedAt: timestamppb.New(reading.RecordedAt)})
	}
	return response, nil
}
