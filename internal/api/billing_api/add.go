package billingapi

import (
	"context"

	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing_api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (api *BillingAPI) CreateTariff(ctx context.Context, request *billingpb.CreateTariffRequest) (*billingpb.CreateTariffResponse, error) {
	tariff, err := api.service.CreateTariff(ctx, request.MeterId, request.Tariff)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"не удалось создать тариф: %v",
			err,
		)
	}

	return &billingpb.CreateTariffResponse{
		MeterId:   tariff.MeterID,
		Tariff:    tariff.Value,
		CreatedAt: timestamppb.New(tariff.CreatedAt),
	}, nil
}
