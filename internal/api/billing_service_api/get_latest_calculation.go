package billing_service_api

import (
	"context"

	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
)

func (a *BillingServiceAPI) GetLatestCalculation(ctx context.Context, req *billingpb.GetLatestCalculationRequest) (*billingpb.Calculation, error) {
	calculation, err := a.billingService.LatestCalculation(ctx, req.MeterId)
	if err != nil {
		return nil, billingError(err)
	}
	return calculationResponse(calculation), nil
}
