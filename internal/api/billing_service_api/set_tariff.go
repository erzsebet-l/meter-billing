package billing_service_api

import (
	"context"

	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
)

func (a *BillingServiceAPI) SetTariff(ctx context.Context, req *billingpb.SetTariffRequest) (*billingpb.Tariff, error) {
	tariff, err := a.billingService.SetTariff(ctx, req.MeterId, req.Rate)
	if err != nil {
		return nil, billingError(err)
	}
	return &billingpb.Tariff{MeterId: tariff.MeterID, Rate: tariff.Rate}, nil
}
