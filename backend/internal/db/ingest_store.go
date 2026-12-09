package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zeus-monitoring/backend/internal/models"
)

// ReadingStore defines batch persistence operations required by the MQTT ingestor.
type ReadingStore interface {
	ResolveDevices(ctx context.Context, externalIDs []string) (map[string]int64, error)
	InsertReadingsBatch(ctx context.Context, readings []models.SensorReading) error
}

// TimescaleStore implements ReadingStore against TimescaleDB using pgxpool.
type TimescaleStore struct {
	pool *pgxpool.Pool
}

// NewTimescaleStore constructs a TimescaleStore backed by the given connection pool.
func NewTimescaleStore(pool *pgxpool.Pool) *TimescaleStore {
	return &TimescaleStore{pool: pool}
}

const resolveDevicesSQL = `
INSERT INTO devices (external_id)
SELECT UNNEST($1::text[])
ON CONFLICT (external_id) DO UPDATE SET external_id = EXCLUDED.external_id
RETURNING external_id, id
`

// ResolveDevices batch-upserts external device IDs and returns a map of external_id to internal id.
func (s *TimescaleStore) ResolveDevices(ctx context.Context, externalIDs []string) (map[string]int64, error) {
	if len(externalIDs) == 0 {
		return map[string]int64{}, nil
	}

	unique := make([]string, 0, len(externalIDs))
	seen := make(map[string]struct{}, len(externalIDs))
	for _, id := range externalIDs {
		if id == "" {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
	}
	if len(unique) == 0 {
		return map[string]int64{}, nil
	}

	rows, err := s.pool.Query(ctx, resolveDevicesSQL, unique)
	if err != nil {
		return nil, fmt.Errorf("resolve devices: %w", err)
	}
	defer rows.Close()

	resolved := make(map[string]int64, len(unique))
	for rows.Next() {
		var extID string
		var devID int64
		if err := rows.Scan(&extID, &devID); err != nil {
			return nil, fmt.Errorf("scan resolved device: %w", err)
		}
		resolved[extID] = devID
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate resolved devices: %w", err)
	}

	return resolved, nil
}

const insertReadingsBatchSQL = `
INSERT INTO sensor_readings (
	time,
	device_id,
	sequence_no,
	temperature_c,
	humidity_pct,
	latitude,
	longitude
)
SELECT * FROM UNNEST(
	$1::timestamptz[],
	$2::bigint[],
	$3::bigint[],
	$4::real[],
	$5::real[],
	$6::real[],
	$7::real[]
)
ON CONFLICT (device_id, time, sequence_no) DO NOTHING
`

// InsertReadingsBatch inserts a batch of sensor readings idempotently in a single round-trip.
func (s *TimescaleStore) InsertReadingsBatch(ctx context.Context, readings []models.SensorReading) error {
	if len(readings) == 0 {
		return nil
	}

	times := make([]time.Time, len(readings))
	deviceIDs := make([]int64, len(readings))
	seqNos := make([]int64, len(readings))
	temps := make([]float32, len(readings))
	humidities := make([]float32, len(readings))
	lats := make([]*float32, len(readings))
	lons := make([]*float32, len(readings))

	for i, r := range readings {
		times[i] = r.Time
		deviceIDs[i] = r.DeviceID
		seqNos[i] = r.SequenceNo
		temps[i] = r.TemperatureC
		humidities[i] = r.HumidityPct
		lats[i] = r.Latitude
		lons[i] = r.Longitude
	}

	if _, err := s.pool.Exec(ctx, insertReadingsBatchSQL, times, deviceIDs, seqNos, temps, humidities, lats, lons); err != nil {
		return fmt.Errorf("insert sensor readings batch: %w", err)
	}

	return nil
}
