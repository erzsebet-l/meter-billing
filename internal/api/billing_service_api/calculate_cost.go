package billing_service_api

import (
	"context"

	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
)

func (a *BillingServiceAPI) CalculateCost(ctx context.Context, req *billingpb.CalculateCostRequest) (*billingpb.CalculateCostResponse, error) {
	rate, amount, err := a.billingService.CalculateCost(ctx, req.MeterId, req.PreviousValue, req.CurrentValue)
	if err != nil {
		return nil, billingError(err)
	}
	return &billingpb.CalculateCostResponse{Rate: rate, Amount: amount}, nil
}
