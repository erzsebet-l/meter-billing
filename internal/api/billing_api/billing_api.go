package billingapi

import (
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing_api"
	billingService "github.com/erzsebet-l/meter-billing/internal/services/billingService"
)

type BillingAPI struct {
	billingpb.UnimplementedBillingServiceServer
	service *billingService.BillingService
}

func NewBillingAPI(service *billingService.BillingService) *BillingAPI {
	return &BillingAPI{
		service: service,
	}
}
