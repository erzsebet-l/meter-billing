package bootstrap

import (
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
	"github.com/erzsebet-l/meter-billing/internal/producer"
	"github.com/erzsebet-l/meter-billing/internal/services/meterService"
	"github.com/erzsebet-l/meter-billing/internal/storage/pgstorage"
	"github.com/erzsebet-l/meter-billing/internal/storage/redisstorage"
)

func InitMeterService(storage *pgstorage.Storage, cache *redisstorage.Storage, billing billingpb.BillingServiceClient, producer *reading_producer.Producer) *meterService.Service {
	return meterService.New(storage, cache, billing, producer)
}
