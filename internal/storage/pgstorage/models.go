package pgstorage

import "time"

type MeterInfo struct {
	MeterID   string    `db:"meter_id"`
	CreatedAt time.Time `db:"created_at"`
}

type MeterReading struct {
	ID         int64     `db:"id"`
	MeterID    string    `db:"meter_id"`
	Value      float64   `db:"value"`
	RecordedAt time.Time `db:"recorded_at"`
}

type TariffInfo struct {
	ID        int64     `db:"id"`
	MeterID   string    `db:"meter_id"`
	Value     float64   `db:"value"`
	CreatedAt time.Time `db:"created_at"`
}

type BillInfo struct {
	ReadingID  int64     `db:"reading_id"`
	MeterID    string    `db:"meter_id"`
	Difference float64   `db:"difference"`
	Tariff     float64   `db:"tariff"`
	Amount     float64   `db:"amount"`
	CreatedAt  time.Time `db:"created_at"`
}

const (
	metersTableName   = "meter.meters"
	readingsTableName = "meter.readings"
	tariffsTableName  = "billing.tariffs"
	chargesTableName  = "billing.charges"
)
