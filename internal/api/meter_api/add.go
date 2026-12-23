package meterapi

import (
	"context"

	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (api *MeterAPI) CreateMeter(ctx context.Context, request *meterpb.CreateMeterRequest) (*meterpb.CreateMeterResponse, error) {
	meter, err := api.service.CreateMeter(ctx, request.MeterId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "не удалось создать счетчик: %v", err)
	}

	return &meterpb.CreateMeterResponse{
		MeterId:   meter.ID,
		CreatedAt: timestamppb.New(meter.CreatedAt),
	}, nil
}

func (api *MeterAPI) CreateReading(ctx context.Context, request *meterpb.CreateReadingRequest) (*meterpb.CreateReadingResponse, error) {
	reading, estimatedAmount, err := api.service.CreateReading(ctx, request.MeterId, request.Reading)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "не удалось добавить показание счетчика: %v", err)
	}

	return &meterpb.CreateReadingResponse{
		Id:            reading.ID,
		MeterId:       reading.MeterID,
		Value:         reading.Value,
		PreviousValue: reading.PreviousValue,
		HasPrevious:   reading.HasPrevious,
		RecordedAt:    timestamppb.New(reading.RecordedAt),
		Amount:        estimatedAmount,
	}, nil
}
