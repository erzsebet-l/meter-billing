package meterService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
	billingpb "github.com/erzsebet-l/meter-billing/internal/pb/billing"
)

type Storage interface {
	RegisterMeter(context.Context, string) (*models.Meter, error)
	GetMeter(context.Context, string) (*models.Meter, error)
	LatestReading(context.Context, string) (*models.Reading, error)
	SaveReading(context.Context, string, float64) (*models.Reading, error)
	ListReadings(context.Context, string) ([]*models.Reading, error)
}

type Cache interface {
	GetLatestReading(context.Context, string) (*models.Reading, error)
	SetLatestReading(context.Context, *models.Reading) error
}

type ReadingPublisher interface {
	Produce(context.Context, models.ReadingEvent) error
}

type Service struct {
	storage   Storage
	cache     Cache
	billing   billingpb.BillingServiceClient
	publisher ReadingPublisher
}

func New(storage Storage, cache Cache, billing billingpb.BillingServiceClient, publisher ReadingPublisher) *Service {
	return &Service{storage: storage, cache: cache, billing: billing, publisher: publisher}
}
