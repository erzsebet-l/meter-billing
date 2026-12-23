package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/erzsebet-l/meter-billing/internal/models"
)

func (storage *PGStorage) AddMeter(ctx context.Context, meter *models.Meter) error {
	query := squirrel.Insert(metersTableName).
		Columns("meter_id").
		Values(meter.ID).
		Suffix("RETURNING created_at").
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("не удалось сформировать запрос добавления счётчика: %w", err)
	}

	if err := storage.db.QueryRow(ctx, queryText, args...).
		Scan(&meter.CreatedAt); err != nil {
		return fmt.Errorf("не удалось добавить счётчик: %w", err)
	}
	return nil
}

func (storage *PGStorage) AddReading(ctx context.Context, reading *models.Reading) error {
	query := squirrel.Insert(readingsTableName).
		Columns("meter_id", "value").
		Values(reading.MeterID, reading.Value).
		Suffix("RETURNING id, recorded_at").
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("не удалось сформировать запрос добавления показания: %w", err)
	}

	if err := storage.db.QueryRow(ctx, queryText, args...).
		Scan(&reading.ID, &reading.RecordedAt); err != nil {
		return fmt.Errorf("не удалось добавить показание: %w", err)
	}
	return nil
}

func (storage *PGStorage) AddTariff(ctx context.Context, tariff *models.Tariff) error {
	query := squirrel.Insert(tariffsTableName).
		Columns("meter_id", "value").
		Values(tariff.MeterID, tariff.Value).
		Suffix("RETURNING created_at").
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("не удалось сформировать запрос добавления тарифа: %w", err)
	}

	if err := storage.db.QueryRow(ctx, queryText, args...).
		Scan(&tariff.CreatedAt); err != nil {
		return fmt.Errorf("не удалось добавить тариф: %w", err)
	}

	return nil
}

func (storage *PGStorage) AddBill(ctx context.Context, bill *models.Bill) error {
	query := squirrel.Insert(chargesTableName).
		Columns(
			"reading_id",
			"meter_id",
			"difference",
			"tariff",
			"amount",
		).
		Values(
			bill.ReadingID,
			bill.MeterID,
			bill.Difference,
			bill.Tariff,
			bill.Amount,
		).
		Suffix("ON CONFLICT (reading_id) DO NOTHING").
		PlaceholderFormat(squirrel.Dollar)

	queryText, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("не удалось сформировать запрос сохранения начисления: %w", err)
	}

	if _, err := storage.db.Exec(ctx, queryText, args...); err != nil {
		return fmt.Errorf("не удалось сохранить начисление: %w", err)
	}

	return nil
}
