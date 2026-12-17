package pgstorage

const schemaSQL = `
CREATE SCHEMA IF NOT EXISTS meter;
CREATE SCHEMA IF NOT EXISTS billing;

CREATE TABLE IF NOT EXISTS meter.meters (
    meter_id TEXT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS meter.readings (
    id BIGSERIAL PRIMARY KEY,
    meter_id TEXT NOT NULL REFERENCES meter.meters(meter_id),
    value DOUBLE PRECISION NOT NULL CHECK (value >= 0),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS readings_meter_recorded_idx
    ON meter.readings (meter_id, recorded_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS billing.tariffs (
    meter_id TEXT PRIMARY KEY,
    rate DOUBLE PRECISION NOT NULL CHECK (rate >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS billing.calculations (
    id BIGSERIAL PRIMARY KEY,
    reading_id BIGINT NOT NULL UNIQUE,
    meter_id TEXT NOT NULL,
    previous_value DOUBLE PRECISION NOT NULL,
    current_value DOUBLE PRECISION NOT NULL,
    rate DOUBLE PRECISION NOT NULL,
    amount DOUBLE PRECISION NOT NULL,
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS calculations_meter_created_idx
    ON billing.calculations (meter_id, calculated_at DESC, id DESC);
`
