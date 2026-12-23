package meterapi

import (
	"context"

	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter_api"
	meterModels "github.com/erzsebet-l/meter-billing/internal/pb/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (api *MeterAPI) GetMeters(ctx context.Context, _ *meterpb.GetMetersRequest) (*meterpb.GetMetersResponse, error) {
	meters, err := api.service.GetMeters(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "не удалось получить список счетчиков: %v", err)
	}

	response := &meterpb.GetMetersResponse{
		Meters: make([]*meterModels.Meter, 0, len(meters)),
	}

	for _, meter := range meters {
		response.Meters = append(response.Meters, &meterModels.Meter{
			MeterId:   meter.ID,
			CreatedAt: timestamppb.New(meter.CreatedAt),
		})
	}
	return response, nil
}

func (api *MeterAPI) GetReadings(ctx context.Context, request *meterpb.GetReadingsRequest) (*meterpb.GetReadingsResponse, error) {
	readings, err := api.service.GetReadings(ctx, request.MeterId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "не удалось получить показания счетчика: %v", err)
	}

	response := &meterpb.GetReadingsResponse{
		Readings: make([]*meterModels.Reading, 0, len(readings)),
	}

	for _, reading := range readings {
		response.Readings = append(response.Readings, &meterModels.Reading{
			Id:            reading.ID,
			MeterId:       reading.MeterID,
			Value:         reading.Value,
			PreviousValue: reading.PreviousValue,
			HasPrevious:   reading.HasPrevious,
			RecordedAt:    timestamppb.New(reading.RecordedAt),
		})
	}
	return response, nil
}
