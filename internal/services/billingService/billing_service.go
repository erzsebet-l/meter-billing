package billingService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

type BillingStorage interface {
	AddTariff(ctx context.Context, tariff *models.Tariff) error
	GetLatestTariff(ctx context.Context, meterID string) (*models.Tariff, error)
	AddBill(ctx context.Context, bill *models.Bill) error
}

type BillingCache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string) error
}

type BillingService struct {
	storage BillingStorage
	cache   BillingCache
}

func NewBillingService(storage BillingStorage, cache BillingCache) *BillingService {
	return &BillingService{
		storage: storage,
		cache:   cache,
	}
}

func (service *BillingService) GetTariff(ctx context.Context, meterID string) (float64, error) {
	return service.getTariff(ctx, meterID)
}
