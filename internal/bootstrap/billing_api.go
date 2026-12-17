package bootstrap

import (
	"github.com/erzsebet-l/meter-billing/internal/api/billing_service_api"
	"github.com/erzsebet-l/meter-billing/internal/services/billingService"
)

func InitBillingServiceAPI(service *billingService.Service) *billing_service_api.BillingServiceAPI {
	return billing_service_api.NewBillingServiceAPI(service)
}
