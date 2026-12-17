package billingService

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

type Storage interface {
	SaveTariff(context.Context, models.Tariff) error
	GetTariff(context.Context, string) (*models.Tariff, error)
	SaveCalculation(context.Context, models.Calculation, int64) (*models.Calculation, error)
	LatestCalculation(context.Context, string) (*models.Calculation, error)
}

type Cache interface {
	GetTariff(context.Context, string) (*float64, error)
	SetTariff(context.Context, string, float64) error
}

type Service struct {
	storage Storage
	cache   Cache
}

func New(storage Storage, cache Cache) *Service { return &Service{storage: storage, cache: cache} }
