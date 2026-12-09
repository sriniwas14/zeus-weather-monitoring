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
	registered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	latest_time TIMESTAMPTZ,
	latest_sequence_no BIGINT,
	latest_temperature_c REAL,
	latest_humidity_pct REAL,
	latest_latitude REAL,
	latest_longitude REAL,
	latest_received_at TIMESTAMPTZ
);

ALTER TABLE devices ADD COLUMN IF NOT EXISTS latest_time TIMESTAMPTZ;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS latest_sequence_no BIGINT;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS latest_temperature_c REAL;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS latest_humidity_pct REAL;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS latest_latitude REAL;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS latest_longitude REAL;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS latest_received_at TIMESTAMPTZ;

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

ALTER TABLE sensor_readings SET (
	timescaledb.compress,
	timescaledb.compress_segmentby = 'device_id'
);

SELECT add_compression_policy('sensor_readings', INTERVAL '1 day', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS idx_sensor_readings_time_seq
	ON sensor_readings (time DESC, sequence_no DESC);

CREATE INDEX IF NOT EXISTS idx_devices_updated_at
	ON devices (COALESCE(latest_time, registered_at) DESC, external_id ASC);
`

// EnsureSchema idempotently creates tables, latest columns, hypertable, and compression policy.
func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		return fmt.Errorf("ensure schema: %w", err)
	}
	return nil
}
