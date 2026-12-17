package pgstorage

import (
	"context"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (s *Storage) RegisterMeter(ctx context.Context, meterID string) (*models.Meter, error) {
	const query = `INSERT INTO meter.meters (meter_id) VALUES ($1)
ON CONFLICT (meter_id) DO UPDATE SET meter_id = EXCLUDED.meter_id
RETURNING meter_id, created_at`
	var meter models.Meter
	if err := s.db.QueryRow(ctx, query, meterID).Scan(&meter.ID, &meter.CreatedAt); err != nil {
		return nil, fmt.Errorf("не удалось зарегистрировать счётчик: %w", err)
	}
	return &meter, nil
}

func (s *Storage) SaveReading(ctx context.Context, meterID string, value float64) (*models.Reading, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось начать транзакцию для показания: %w", err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO meter.meters (meter_id) VALUES ($1) ON CONFLICT DO NOTHING`, meterID); err != nil {
		return nil, fmt.Errorf("не удалось проверить запись счётчика: %w", err)
	}
	var reading models.Reading
	err = tx.QueryRow(ctx, `INSERT INTO meter.readings (meter_id, value)
VALUES ($1, $2) RETURNING id, meter_id, value, recorded_at`, meterID, value).
		Scan(&reading.ID, &reading.MeterID, &reading.Value, &reading.RecordedAt)
	if err != nil {
		return nil, fmt.Errorf("не удалось сохранить показание: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("не удалось подтвердить сохранение показания: %w", err)
	}
	return &reading, nil
}

func (s *Storage) SaveTariff(ctx context.Context, tariff models.Tariff) error {
	_, err := s.db.Exec(ctx, `INSERT INTO billing.tariffs (meter_id, rate) VALUES ($1, $2)
ON CONFLICT (meter_id) DO UPDATE SET rate = EXCLUDED.rate, updated_at = now()`, tariff.MeterID, tariff.Rate)
	if err != nil {
		return fmt.Errorf("не удалось сохранить тариф: %w", err)
	}
	return nil
}

func (s *Storage) SaveCalculation(ctx context.Context, calculation models.Calculation, readingID int64) (*models.Calculation, error) {
	const query = `INSERT INTO billing.calculations
(reading_id, meter_id, previous_value, current_value, rate, amount)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (reading_id) DO UPDATE SET reading_id = EXCLUDED.reading_id
RETURNING id, calculated_at`
	err := s.db.QueryRow(ctx, query, readingID, calculation.MeterID, calculation.Previous,
		calculation.Current, calculation.Rate, calculation.Amount).
		Scan(&calculation.ID, &calculation.CalculatedAt)
	if err != nil {
		return nil, fmt.Errorf("не удалось сохранить расчёт: %w", err)
	}
	return &calculation, nil
}
