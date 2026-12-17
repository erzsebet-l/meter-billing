package billing_service_api

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
)

type billingService interface {
	SetTariff(context.Context, string, float64) (*models.Tariff, error)
	GetTariff(context.Context, string) (*models.Tariff, error)
	LatestCalculation(context.Context, string) (*models.Calculation, error)
	CalculateCost(context.Context, string, float64, float64) (float64, float64, error)
}

type BillingServiceAPI struct {
	billingpb.UnimplementedBillingServiceServer
	billingService billingService
}

func NewBillingServiceAPI(service billingService) *BillingServiceAPI {
	return &BillingServiceAPI{billingService: service}
}
