package models

import "time"

type Meter struct {
	ID        string
	CreatedAt time.Time
}

type Reading struct {
	ID            int64
	MeterID       string
	Value         float64
	PreviousValue float64
	HasPrevious   bool
	Amount        float64
	RecordedAt    time.Time
}

type Tariff struct {
	MeterID   string
	Value     float64
	CreatedAt time.Time
}

type Bill struct {
	ReadingID  int64
	MeterID    string
	Difference float64
	Tariff     float64
	Amount     float64
	CreatedAt  time.Time
}
