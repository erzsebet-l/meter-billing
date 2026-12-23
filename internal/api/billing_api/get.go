package billingapi

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (api *BillingAPI) GetTariff(ctx context.Context, request *billingpb.GetTariffRequest) (*billingpb.GetTariffResponse, error) {
	tariff, err := api.service.GetTariff(ctx, request.MeterId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "не удалось получить тариф счетчика: %v", err)
	}

	return &billingpb.GetTariffResponse{
		MeterId: request.MeterId,
		Tariff:  tariff,
	}, nil
}

func (api *BillingAPI) CalculateNow(ctx context.Context, request *billingpb.CalculateNowRequest) (*billingpb.CalculateNowResponse, error) {
	reading := &models.Reading{
		MeterID:       request.MeterId,
		Value:         request.CurrentValue,
		PreviousValue: request.PreviousValue,
		HasPrevious:   request.HasPrevious,
	}
	amount, err := api.service.CalculateNow(ctx, reading)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "не удалось рассчитать сумму: %v", err)
	}
	return &billingpb.CalculateNowResponse{
		MeterId: request.MeterId,
		Amount:  amount,
	}, nil
}
