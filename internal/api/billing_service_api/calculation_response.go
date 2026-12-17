package billing_service_api

import (
	"github.com/erzsebet-l/meter-billing/internal/models"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func calculationResponse(calculation *models.Calculation) *billingpb.Calculation {
	return &billingpb.Calculation{Id: calculation.ID, MeterId: calculation.MeterID,
		PreviousValue: calculation.Previous, CurrentValue: calculation.Current,
		Rate: calculation.Rate, Amount: calculation.Amount,
		CalculatedAt: timestamppb.New(calculation.CalculatedAt)}
}
