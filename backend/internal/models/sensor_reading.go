package models

import "time"

// SensorReading represents a row in the sensor_readings table.
type SensorReading struct {
	Time         time.Time `json:"time" db:"time"`
	DeviceID     int64     `json:"device_id" db:"device_id"`
	SequenceNo   int64     `json:"sequence_no" db:"sequence_no"`
	TemperatureC float32   `json:"temperature_c" db:"temperature_c"`
	HumidityPct  float32   `json:"humidity_pct" db:"humidity_pct"`
	Latitude     *float32  `json:"latitude,omitempty" db:"latitude"`
	Longitude    *float32  `json:"longitude,omitempty" db:"longitude"`
	ReceivedAt   time.Time `json:"received_at" db:"received_at"`
}
