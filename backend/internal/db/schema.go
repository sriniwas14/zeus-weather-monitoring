package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS devices (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	external_id TEXT UNIQUE NOT NULL,
	device_type TEXT,
	registered_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS sensor_readings (
	time TIMESTAMPTZ NOT NULL,
	device_id BIGINT NOT NULL,
	sequence_no BIGINT NOT NULL,
	temperature_c REAL NOT NULL,
	humidity_pct REAL NOT NULL,
	latitude REAL,
	longitude REAL,
	received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	PRIMARY KEY (device_id, time, sequence_no)
);

SELECT create_hypertable('sensor_readings', 'time', if_not_exists => TRUE);
`

// EnsureSchema idempotently creates the devices and sensor_readings tables and hypertable.
func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		return fmt.Errorf("ensure schema: %w", err)
	}
	return nil
}
