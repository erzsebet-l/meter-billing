package bootstrap

import (
	billingService "github.com/erzsebet-l/meter-billing/internal/services/billingService"
	"github.com/erzsebet-l/meter-billing/internal/storage/pgstorage"
	"github.com/erzsebet-l/meter-billing/internal/storage/rediscache"
)

func InitBillingService(storage *pgstorage.PGStorage, cache *rediscache.RedisCache) *billingService.BillingService {
	return billingService.NewBillingService(storage, cache)
}
