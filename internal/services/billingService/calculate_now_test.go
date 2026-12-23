package billingService

import (
	"context"
	"errors"
	"testing"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/erzsebet-l/meter-billing/internal/services/billingService/mocks"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/suite"
)

type BillingServiceSuite struct {
	suite.Suite
	ctx     context.Context
	storage *mocks.BillingStorage
	cache   *mocks.BillingCache
	service *BillingService
}

func (s *BillingServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewBillingStorage(s.T())
	s.cache = mocks.NewBillingCache(s.T())
	s.service = NewBillingService(s.storage, s.cache)
}

func (s *BillingServiceSuite) TestCalculateNowSuccess() {
	s.cache.EXPECT().Get(s.ctx, "billing:tariff:meter-1").Return("4", nil).Once()
	reading := &models.Reading{MeterID: "meter-1", Value: 150, PreviousValue: 120, HasPrevious: true}

	amount, err := s.service.CalculateNow(s.ctx, reading)

	s.NoError(err)
	s.Equal(float64(120), amount)
}

func (s *BillingServiceSuite) TestCalculateNowWithoutPreviousReading() {
	reading := &models.Reading{MeterID: "meter-1", Value: 150}

	amount, err := s.service.CalculateNow(s.ctx, reading)

	s.NoError(err)
	s.Zero(amount)
}

func (s *BillingServiceSuite) TestCalculateNowStorageError() {
	s.cache.EXPECT().Get(s.ctx, "billing:tariff:meter-1").Return("", redis.Nil).Once()
	s.storage.EXPECT().GetLatestTariff(s.ctx, "meter-1").Return((*models.Tariff)(nil), errors.New("ошибка PostgreSQL")).Once()
	reading := &models.Reading{MeterID: "meter-1", Value: 150, PreviousValue: 120, HasPrevious: true}

	amount, err := s.service.CalculateNow(s.ctx, reading)

	s.Error(err)
	s.Zero(amount)
}

func TestBillingServiceSuite(t *testing.T) {
	suite.Run(t, new(BillingServiceSuite))
}
