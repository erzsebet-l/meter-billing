package models

import "time"

type Meter struct {
	ID        string
	CreatedAt time.Time
}

type Reading struct {
	ID          int64
	MeterID     string
	Value       float64
	RecordedAt  time.Time
	Previous    float64
	HasPrevious bool
}

type ReadingEvent struct {
	ReadingID   int64     `json:"reading_id"`
	MeterID     string    `json:"meter_id"`
	Previous    float64   `json:"previous_value"`
	Current     float64   `json:"current_value"`
	HasPrevious bool      `json:"has_previous"`
	RecordedAt  time.Time `json:"recorded_at"`
}

type Tariff struct {
	MeterID string
	Rate    float64
}

type Calculation struct {
	ID           int64
	MeterID      string
	Previous     float64
	Current      float64
	Rate         float64
	Amount       float64
	CalculatedAt time.Time
}
