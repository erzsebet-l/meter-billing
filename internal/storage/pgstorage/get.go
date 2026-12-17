package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/erzsebet-l/meter-billing/internal/models"
	"github.com/jackc/pgx/v5"
)

func (s *Storage) GetMeter(ctx context.Context, meterID string) (*models.Meter, error) {
	var meter models.Meter
	err := s.db.QueryRow(ctx, `SELECT meter_id, created_at FROM meter.meters WHERE meter_id = $1`, meterID).
		Scan(&meter.ID, &meter.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить счётчик: %w", err)
	}
	return &meter, nil
}

func (s *Storage) LatestReading(ctx context.Context, meterID string) (*models.Reading, error) {
	var reading models.Reading
	err := s.db.QueryRow(ctx, `SELECT id, meter_id, value, recorded_at
FROM meter.readings WHERE meter_id = $1 ORDER BY recorded_at DESC, id DESC LIMIT 1`, meterID).
		Scan(&reading.ID, &reading.MeterID, &reading.Value, &reading.RecordedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить последнее показание: %w", err)
	}
	return &reading, nil
}

func (s *Storage) ListReadings(ctx context.Context, meterID string) ([]*models.Reading, error) {
	rows, err := s.db.Query(ctx, `SELECT id, meter_id, value, recorded_at FROM meter.readings
WHERE meter_id = $1 ORDER BY recorded_at, id`, meterID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список показаний: %w", err)
	}
	defer rows.Close()
	var result []*models.Reading
	for rows.Next() {
		var reading models.Reading
		if err := rows.Scan(&reading.ID, &reading.MeterID, &reading.Value, &reading.RecordedAt); err != nil {
			return nil, fmt.Errorf("не удалось прочитать показание: %w", err)
		}
		result = append(result, &reading)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("не удалось получить показания: %w", err)
	}
	return result, nil
}

func (s *Storage) GetTariff(ctx context.Context, meterID string) (*models.Tariff, error) {
	var tariff models.Tariff
	err := s.db.QueryRow(ctx, `SELECT meter_id, rate FROM billing.tariffs WHERE meter_id = $1`, meterID).
		Scan(&tariff.MeterID, &tariff.Rate)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить тариф: %w", err)
	}
	return &tariff, nil
}

func (s *Storage) LatestCalculation(ctx context.Context, meterID string) (*models.Calculation, error) {
	var calculation models.Calculation
	err := s.db.QueryRow(ctx, `SELECT id, meter_id, previous_value, current_value, rate, amount, calculated_at
FROM billing.calculations WHERE meter_id = $1 ORDER BY calculated_at DESC, id DESC LIMIT 1`, meterID).
		Scan(&calculation.ID, &calculation.MeterID, &calculation.Previous, &calculation.Current,
			&calculation.Rate, &calculation.Amount, &calculation.CalculatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить последний расчёт: %w", err)
	}
	return &calculation, nil
}
