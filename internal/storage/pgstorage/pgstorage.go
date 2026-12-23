package pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connectionString string) (*PGStorage, error) {
	poolConfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга конфига: %w", err)
	}

	db, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения: %w", err)
	}

	storage := &PGStorage{db: db}
	if err := storage.initSchemas(); err != nil {
		db.Close()
		return nil, err
	}

	return storage, nil
}

func (storage *PGStorage) initSchemas() error {
	queries := []string{
		"CREATE SCHEMA IF NOT EXISTS meter",
		"CREATE SCHEMA IF NOT EXISTS billing",
	}

	for _, query := range queries {
		if _, err := storage.db.Exec(context.Background(), query); err != nil {
			return fmt.Errorf("не удалось создать схему: %w", err)
		}
	}

	return nil
}

func (storage *PGStorage) InitTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS meter.meters (
			meter_id TEXT PRIMARY KEY,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS meter.readings (
			id BIGSERIAL PRIMARY KEY,
			meter_id TEXT NOT NULL REFERENCES meter.meters(meter_id),
			value DOUBLE PRECISION NOT NULL CHECK (value >= 0),
			recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS billing.tariffs (
			id BIGSERIAL PRIMARY KEY,
			meter_id TEXT NOT NULL REFERENCES meter.meters(meter_id),
			value DOUBLE PRECISION NOT NULL CHECK (value >= 0),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS billing.charges (
			reading_id BIGINT PRIMARY KEY REFERENCES meter.readings(id),
			meter_id TEXT NOT NULL REFERENCES meter.meters(meter_id),
			difference DOUBLE PRECISION NOT NULL,
			tariff DOUBLE PRECISION NOT NULL,
			amount DOUBLE PRECISION NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
	}

	for _, query := range queries {
		if _, err := storage.db.Exec(context.Background(), query); err != nil {
			return fmt.Errorf("не удалось создать таблицу: %w", err)
		}
	}

	return nil
}
