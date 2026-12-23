package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (storage *PGStorage) GetMeters(ctx context.Context) ([]*models.Meter, error) {
	query := squirrel.Select("meter_id", "created_at").
		From(metersTableName).
		OrderBy("meter_id").
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("не удалось сформировать запрос получения счётчиков: %w", err)
	}

	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить счётчики: %w", err)
	}
	defer rows.Close()

	var meters []*models.Meter
	for rows.Next() {
		var meter models.Meter
		if err := rows.Scan(&meter.ID, &meter.CreatedAt); err != nil {
			return nil, fmt.Errorf("не удалось прочитать счётчик: %w", err)
		}
		meters = append(meters, &meter)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка чтения списка счётчиков: %w", err)
	}

	return meters, nil
}

func (storage *PGStorage) GetReadings(ctx context.Context, meterID string) ([]*models.Reading, error) {
	query := squirrel.Select("id", "meter_id", "value", "recorded_at").
		From(readingsTableName).
		Where(squirrel.Eq{"meter_id": meterID}).
		OrderBy("id ASC").
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("не удалось сформировать запрос получения показаний: %w", err)
	}

	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить показания: %w", err)
	}
	defer rows.Close()
	var readings []*models.Reading
	var previousValue float64
	hasPrevious := false

	for rows.Next() {
		reading := &models.Reading{}
		if err := rows.Scan(
			&reading.ID,
			&reading.MeterID,
			&reading.Value,
			&reading.RecordedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать показание: %w", err)
		}

		reading.PreviousValue = previousValue
		reading.HasPrevious = hasPrevious
		readings = append(readings, reading)

		previousValue = reading.Value
		hasPrevious = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка чтения списка показаний: %w", err)
	}

	return readings, nil
}

func (storage *PGStorage) GetLastReading(ctx context.Context, meterID string) (*models.Reading, error) {
	query := squirrel.Select("id", "meter_id", "value", "recorded_at").
		From(readingsTableName).
		Where(squirrel.Eq{"meter_id": meterID}).
		OrderBy("id DESC").
		Limit(1).
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("не удалось сформировать запрос последнего показания: %w", err)
	}

	var reading models.Reading
	if err := storage.db.QueryRow(ctx, queryText, args...).Scan(
		&reading.ID,
		&reading.MeterID,
		&reading.Value,
		&reading.RecordedAt,
	); err != nil {
		return nil, fmt.Errorf("не удалось получить последнее показание: %w", err)
	}

	return &reading, nil
}

func (storage *PGStorage) GetLatestTariff(ctx context.Context, meterID string) (*models.Tariff, error) {
	query := squirrel.Select("meter_id", "value", "created_at").
		From(tariffsTableName).
		Where(squirrel.Eq{"meter_id": meterID}).
		OrderBy("created_at DESC", "id DESC").
		Limit(1).
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("не удалось сформировать запрос последнего тарифа: %w", err)
	}

	var tariff models.Tariff
	if err := storage.db.QueryRow(ctx, queryText, args...).Scan(
		&tariff.MeterID,
		&tariff.Value,
		&tariff.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("не удалось получить последний тариф: %w", err)
	}

	return &tariff, nil
}
