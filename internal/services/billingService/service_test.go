package billingService

import (
	"context"
	"errors"
	"testing"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/erzsebet-l/meter-billing/internal/services/billingService/mocks"
	"github.com/stretchr/testify/suite"
)

type BillingServiceSuite struct {
	suite.Suite
	ctx     context.Context
	storage *mocks.Storage
	cache   *mocks.Cache
	service *Service
}

func (s *BillingServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewStorage(s.T())
	s.cache = mocks.NewCache(s.T())
	s.service = New(s.storage, s.cache)
}

func (s *BillingServiceSuite) TestCalculateCost() {
	tariff := &models.Tariff{MeterID: "meter-1", Rate: 10.5}
	s.cache.On("GetTariff", s.ctx, "meter-1").Return((*float64)(nil), nil).Once()
	s.storage.On("GetTariff", s.ctx, "meter-1").Return(tariff, nil).Once()
	s.cache.On("SetTariff", s.ctx, "meter-1", 10.5).Return(nil).Once()
	rate, amount, err := s.service.CalculateCost(s.ctx, "meter-1", 100, 104)
	s.NoError(err)
	s.Equal(10.5, rate)
	s.Equal(42.0, amount)
}

func (s *BillingServiceSuite) TestCalculateCostRejectsLowerReading() {
	_, _, err := s.service.CalculateCost(s.ctx, "meter-1", 105, 104)
	s.ErrorIs(err, ErrInvalid)
}

func (s *BillingServiceSuite) TestSetTariffStoresAndCachesTariff() {
	want := models.Tariff{MeterID: "meter-2", Rate: 8}
	s.storage.On("SaveTariff", s.ctx, want).Return(nil).Once()
	s.cache.On("SetTariff", s.ctx, "meter-2", 8.0).Return(nil).Once()

	got, err := s.service.SetTariff(s.ctx, " meter-2 ", 8)

	s.NoError(err)
	s.Equal(&want, got)
}

func (s *BillingServiceSuite) TestSetTariffStorageError() {
	wantErr := errors.New("ошибка хранилища")
	want := models.Tariff{MeterID: "meter-2", Rate: 8}
	s.storage.On("SaveTariff", s.ctx, want).Return(wantErr).Once()

	got, err := s.service.SetTariff(s.ctx, "meter-2", 8)

	s.Nil(got)
	s.ErrorIs(err, wantErr)
}

func (s *BillingServiceSuite) TestProcessReadingSavesCalculation() {
	rate := 10.0
	want := models.Calculation{MeterID: "meter-1", Previous: 100, Current: 110, Rate: rate, Amount: 100}
	event := models.ReadingEvent{ReadingID: 2, MeterID: "meter-1", Previous: 100, Current: 110, HasPrevious: true}
	s.cache.On("GetTariff", s.ctx, "meter-1").Return(&rate, nil).Once()
	s.storage.On("SaveCalculation", s.ctx, want, int64(2)).Return(&want, nil).Once()

	err := s.service.ProcessReading(s.ctx, event)

	s.NoError(err)
}

func (s *BillingServiceSuite) TestProcessReadingSkipsFirstReading() {
	err := s.service.ProcessReading(s.ctx, models.ReadingEvent{MeterID: "meter-1", Current: 100})
	s.NoError(err)
}

func (s *BillingServiceSuite) TestProcessReadingReturnsErrorWhenTariffMissing() {
	event := models.ReadingEvent{ReadingID: 2, MeterID: "meter-1", Previous: 100, Current: 110, HasPrevious: true}
	s.cache.On("GetTariff", s.ctx, "meter-1").Return((*float64)(nil), nil).Once()
	s.storage.On("GetTariff", s.ctx, "meter-1").Return((*models.Tariff)(nil), nil).Once()

	err := s.service.ProcessReading(s.ctx, event)

	s.ErrorIs(err, ErrNotFound)
}

func (s *BillingServiceSuite) TestLatestCalculationReturnsNotFoundWhenMissing() {
	s.storage.On("LatestCalculation", s.ctx, "meter-1").Return((*models.Calculation)(nil), nil).Once()

	got, err := s.service.LatestCalculation(s.ctx, "meter-1")

	s.Nil(got)
	s.ErrorIs(err, ErrNotFound)
	s.EqualError(err, "расчёты не найдены")
}

func TestBillingServiceSuite(t *testing.T) { suite.Run(t, new(BillingServiceSuite)) }
