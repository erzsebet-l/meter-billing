package meterService

import (
	"context"
	"errors"
	"testing"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/erzsebet-l/meter-billing/internal/services/meterService/mocks"
	"github.com/stretchr/testify/suite"
)

type MeterServiceSuite struct {
	suite.Suite
	ctx       context.Context
	storage   *mocks.Storage
	cache     *mocks.Cache
	publisher *mocks.Publisher
	service   *Service
}

func (s *MeterServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewStorage(s.T())
	s.cache = mocks.NewCache(s.T())
	s.publisher = mocks.NewPublisher(s.T())
	s.service = New(s.storage, s.cache, nil, s.publisher)
}

func (s *MeterServiceSuite) TestRegisterMeterSuccess() {
	want := &models.Meter{ID: "meter-1"}
	s.storage.On("RegisterMeter", s.ctx, "meter-1").Return(want, nil).Once()
	got, err := s.service.RegisterMeter(s.ctx, " meter-1 ")
	s.NoError(err)
	s.Equal(want, got)
}

func (s *MeterServiceSuite) TestRegisterMeterEmptyID() {
	got, err := s.service.RegisterMeter(s.ctx, " ")
	s.Nil(got)
	s.ErrorIs(err, ErrInvalid)
	s.EqualError(err, "неверный запрос счётчика: нужен идентификатор счётчика")
}

func (s *MeterServiceSuite) TestRegisterMeterStorageError() {
	wantErr := errors.New("ошибка хранилища")
	s.storage.On("RegisterMeter", s.ctx, "meter-1").Return((*models.Meter)(nil), wantErr).Once()

	got, err := s.service.RegisterMeter(s.ctx, "meter-1")

	s.Nil(got)
	s.ErrorIs(err, wantErr)
}

func (s *MeterServiceSuite) TestSubmitReadingPublishesEventAndCachesReading() {
	previous := &models.Reading{ID: 1, MeterID: "meter-1", Value: 100}
	reading := &models.Reading{ID: 2, MeterID: "meter-1", Value: 110}
	event := models.ReadingEvent{ReadingID: 2, MeterID: "meter-1", Previous: 100, Current: 110, HasPrevious: true}
	s.storage.On("GetMeter", s.ctx, "meter-1").Return(&models.Meter{ID: "meter-1"}, nil).Once()
	s.cache.On("GetLatestReading", s.ctx, "meter-1").Return(previous, nil).Once()
	s.storage.On("SaveReading", s.ctx, "meter-1", 110.0).Return(reading, nil).Once()
	s.publisher.On("Produce", s.ctx, event).Return(nil).Once()
	s.cache.On("SetLatestReading", s.ctx, reading).Return(nil).Once()

	got, err := s.service.SubmitReading(s.ctx, "meter-1", 110)

	s.NoError(err)
	s.Same(reading, got)
	s.Equal(float64(100), got.Previous)
	s.True(got.HasPrevious)
}

func (s *MeterServiceSuite) TestSubmitReadingRejectsLowerValue() {
	previous := &models.Reading{ID: 1, MeterID: "meter-1", Value: 100}
	s.storage.On("GetMeter", s.ctx, "meter-1").Return(&models.Meter{ID: "meter-1"}, nil).Once()
	s.cache.On("GetLatestReading", s.ctx, "meter-1").Return(previous, nil).Once()

	got, err := s.service.SubmitReading(s.ctx, "meter-1", 99)

	s.Nil(got)
	s.ErrorIs(err, ErrInvalid)
}

func (s *MeterServiceSuite) TestSubmitReadingStorageError() {
	previous := &models.Reading{ID: 1, MeterID: "meter-1", Value: 100}
	wantErr := errors.New("ошибка хранилища")
	s.storage.On("GetMeter", s.ctx, "meter-1").Return(&models.Meter{ID: "meter-1"}, nil).Once()
	s.cache.On("GetLatestReading", s.ctx, "meter-1").Return(previous, nil).Once()
	s.storage.On("SaveReading", s.ctx, "meter-1", 110.0).Return((*models.Reading)(nil), wantErr).Once()

	got, err := s.service.SubmitReading(s.ctx, "meter-1", 110)

	s.Nil(got)
	s.ErrorIs(err, wantErr)
}

func (s *MeterServiceSuite) TestSubmitReadingProducerError() {
	previous := &models.Reading{ID: 1, MeterID: "meter-1", Value: 100}
	reading := &models.Reading{ID: 2, MeterID: "meter-1", Value: 110}
	event := models.ReadingEvent{ReadingID: 2, MeterID: "meter-1", Previous: 100, Current: 110, HasPrevious: true}
	wantErr := errors.New("ошибка отправки события")
	s.storage.On("GetMeter", s.ctx, "meter-1").Return(&models.Meter{ID: "meter-1"}, nil).Once()
	s.cache.On("GetLatestReading", s.ctx, "meter-1").Return(previous, nil).Once()
	s.storage.On("SaveReading", s.ctx, "meter-1", 110.0).Return(reading, nil).Once()
	s.publisher.On("Produce", s.ctx, event).Return(wantErr).Once()

	got, err := s.service.SubmitReading(s.ctx, "meter-1", 110)

	s.Nil(got)
	s.ErrorIs(err, wantErr)
}

func TestMeterServiceSuite(t *testing.T) { suite.Run(t, new(MeterServiceSuite)) }
