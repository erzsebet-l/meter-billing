package billing_service_api

import (
	"context"

	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
)

func (a *BillingServiceAPI) GetTariff(ctx context.Context, req *billingpb.GetTariffRequest) (*billingpb.Tariff, error) {
	tariff, err := a.billingService.GetTariff(ctx, req.MeterId)
	if err != nil {
		return nil, billingError(err)
	}
	return &billingpb.Tariff{MeterId: tariff.MeterID, Rate: tariff.Rate}, nil
}
