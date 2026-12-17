package bootstrap

import (
	"github.com/erzsebet-l/meter-billing/internal/services/billingService"
	"github.com/erzsebet-l/meter-billing/internal/storage/pgstorage"
	"github.com/erzsebet-l/meter-billing/internal/storage/redisstorage"
)

func InitBillingService(storage *pgstorage.Storage, cache *redisstorage.Storage) *billingService.Service {
	return billingService.New(storage, cache)
}
