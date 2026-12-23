package bootstrap

import (
	billingapi "github.com/erzsebet-l/meter-billing/internal/api/billing_api"
	billingService "github.com/erzsebet-l/meter-billing/internal/services/billingService"
)

func InitBillingServiceAPI(service *billingService.BillingService) *billingapi.BillingAPI {
	return billingapi.NewBillingAPI(service)
}
