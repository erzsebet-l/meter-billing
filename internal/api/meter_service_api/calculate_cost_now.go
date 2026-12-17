package meter_service_api

import (
	"context"

	meterpb "github.com/erzsebet-l/meter-billing/internal/pb/meter"
)

func (a *MeterServiceAPI) CalculateCostNow(ctx context.Context, req *meterpb.CalculateCostNowRequest) (*meterpb.CalculateCostNowResponse, error) {
	result, previous, err := a.meterService.CalculateCostNow(ctx, req.MeterId, req.CurrentValue)
	if err != nil {
		return nil, meterError(err)
	}
	return &meterpb.CalculateCostNowResponse{MeterId: req.MeterId, PreviousValue: previous,
		CurrentValue: req.CurrentValue, Tariff: result.Rate, Amount: result.Amount}, nil
}
