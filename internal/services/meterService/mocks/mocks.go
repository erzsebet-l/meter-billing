package mocks

import (
	"context"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/stretchr/testify/mock"
)

type Storage struct{ mock.Mock }

func NewStorage(t interface {
	mock.TestingT
	Cleanup(func())
}) *Storage {
	m := &Storage{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *Storage) RegisterMeter(ctx context.Context, id string) (*models.Meter, error) {
	a := m.Called(ctx, id)
	var result *models.Meter
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Meter)
	}
	return result, a.Error(1)
}
func (m *Storage) GetMeter(ctx context.Context, id string) (*models.Meter, error) {
	a := m.Called(ctx, id)
	var result *models.Meter
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Meter)
	}
	return result, a.Error(1)
}
func (m *Storage) LatestReading(ctx context.Context, id string) (*models.Reading, error) {
	a := m.Called(ctx, id)
	var result *models.Reading
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Reading)
	}
	return result, a.Error(1)
}
func (m *Storage) SaveReading(ctx context.Context, id string, value float64) (*models.Reading, error) {
	a := m.Called(ctx, id, value)
	var result *models.Reading
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Reading)
	}
	return result, a.Error(1)
}
func (m *Storage) ListReadings(ctx context.Context, id string) ([]*models.Reading, error) {
	a := m.Called(ctx, id)
	var result []*models.Reading
	if a.Get(0) != nil {
		result = a.Get(0).([]*models.Reading)
	}
	return result, a.Error(1)
}

type Cache struct{ mock.Mock }

func NewCache(t interface {
	mock.TestingT
	Cleanup(func())
}) *Cache {
	m := &Cache{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *Cache) GetLatestReading(ctx context.Context, id string) (*models.Reading, error) {
	a := m.Called(ctx, id)
	var result *models.Reading
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Reading)
	}
	return result, a.Error(1)
}

func (m *Cache) SetLatestReading(ctx context.Context, reading *models.Reading) error {
	return m.Called(ctx, reading).Error(0)
}

type Publisher struct{ mock.Mock }

func NewPublisher(t interface {
	mock.TestingT
	Cleanup(func())
}) *Publisher {
	m := &Publisher{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *Publisher) Produce(ctx context.Context, event models.ReadingEvent) error {
	return m.Called(ctx, event).Error(0)
}
