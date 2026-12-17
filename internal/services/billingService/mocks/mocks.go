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
func (m *Storage) SaveTariff(ctx context.Context, tariff models.Tariff) error {
	return m.Called(ctx, tariff).Error(0)
}
func (m *Storage) GetTariff(ctx context.Context, id string) (*models.Tariff, error) {
	a := m.Called(ctx, id)
	var result *models.Tariff
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Tariff)
	}
	return result, a.Error(1)
}
func (m *Storage) SaveCalculation(ctx context.Context, calculation models.Calculation, readingID int64) (*models.Calculation, error) {
	a := m.Called(ctx, calculation, readingID)
	var result *models.Calculation
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Calculation)
	}
	return result, a.Error(1)
}
func (m *Storage) LatestCalculation(ctx context.Context, id string) (*models.Calculation, error) {
	a := m.Called(ctx, id)
	var result *models.Calculation
	if a.Get(0) != nil {
		result = a.Get(0).(*models.Calculation)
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
func (m *Cache) GetTariff(ctx context.Context, id string) (*float64, error) {
	a := m.Called(ctx, id)
	var result *float64
	if a.Get(0) != nil {
		result = a.Get(0).(*float64)
	}
	return result, a.Error(1)
}
func (m *Cache) SetTariff(ctx context.Context, id string, rate float64) error {
	return m.Called(ctx, id, rate).Error(0)
}
