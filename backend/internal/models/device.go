package models

import "time"

// Device represents a row in the devices table.
type Device struct {
	ID           int64     `json:"id" db:"id"`
	ExternalID   string    `json:"external_id" db:"external_id"`
	DeviceType   *string   `json:"device_type,omitempty" db:"device_type"`
	RegisteredAt time.Time `json:"registered_at" db:"registered_at"`
}
