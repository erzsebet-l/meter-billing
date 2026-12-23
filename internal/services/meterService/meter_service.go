package meterService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

type meterStorage interface {
	AddMeter(ctx context.Context, meter *models.Meter) error
	AddReading(ctx context.Context, reading *models.Reading) error
	GetMeters(ctx context.Context) ([]*models.Meter, error)
	GetReadings(ctx context.Context, meterID string) ([]*models.Reading, error)
	GetLastReading(ctx context.Context, meterID string) (*models.Reading, error)
}

type meterCache interface {
	Set(ctx context.Context, key string, value string) error
	Get(ctx context.Context, key string) (string, error)
}

type meterReadingsProducer interface {
	PublishReading(ctx context.Context, reading *models.Reading) error
}

type billingClient interface {
	CalculateNow(ctx context.Context, reading *models.Reading) (float64, error)
}

type MeterService struct {
	storage       meterStorage
	cache         meterCache
	producer      meterReadingsProducer
	billingClient billingClient
}

func NewMeterService(storage meterStorage, cache meterCache, producer meterReadingsProducer, billingClient billingClient) *MeterService {
	return &MeterService{
		storage:       storage,
		cache:         cache,
		producer:      producer,
		billingClient: billingClient,
	}
}
