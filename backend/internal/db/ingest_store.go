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
	LoadAllDeviceIDs(ctx context.Context) (map[string]int64, error)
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

// LoadAllDeviceIDs fetches all known external_id -> id mappings to pre-warm the ingestor cache.
func (s *TimescaleStore) LoadAllDeviceIDs(ctx context.Context) (map[string]int64, error) {
	rows, err := s.pool.Query(ctx, `SELECT external_id, id FROM devices`)
	if err != nil {
		return nil, fmt.Errorf("load all device ids: %w", err)
	}
	defer rows.Close()

	out := make(map[string]int64)
	for rows.Next() {
		var extID string
		var id int64
		if err := rows.Scan(&extID, &id); err != nil {
			return nil, fmt.Errorf("scan device id: %w", err)
		}
		out[extID] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate device ids: %w", err)
	}
	return out, nil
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

	return s.updateDeviceLatest(ctx, readings)
}

const updateDeviceLatestSQL = `
UPDATE devices AS d
SET
	latest_time = v.t,
	latest_sequence_no = v.seq,
	latest_temperature_c = v.temp,
	latest_humidity_pct = v.hum,
	latest_latitude = v.lat,
	latest_longitude = v.lon,
	latest_received_at = NOW()
FROM UNNEST(
	$1::bigint[],
	$2::timestamptz[],
	$3::bigint[],
	$4::real[],
	$5::real[],
	$6::real[],
	$7::real[]
) AS v(id, t, seq, temp, hum, lat, lon)
WHERE d.id = v.id
  AND (d.latest_time IS NULL OR v.t >= d.latest_time)
`

func (s *TimescaleStore) updateDeviceLatest(ctx context.Context, readings []models.SensorReading) error {
	latestByDevice := make(map[int64]models.SensorReading, len(readings))
	for _, r := range readings {
		cur, ok := latestByDevice[r.DeviceID]
		if !ok || r.Time.After(cur.Time) || (r.Time.Equal(cur.Time) && r.SequenceNo > cur.SequenceNo) {
			latestByDevice[r.DeviceID] = r
		}
	}

	n := len(latestByDevice)
	ids := make([]int64, 0, n)
	times := make([]time.Time, 0, n)
	seqs := make([]int64, 0, n)
	temps := make([]float32, 0, n)
	hums := make([]float32, 0, n)
	lats := make([]*float32, 0, n)
	lons := make([]*float32, 0, n)

	for _, r := range latestByDevice {
		ids = append(ids, r.DeviceID)
		times = append(times, r.Time)
		seqs = append(seqs, r.SequenceNo)
		temps = append(temps, r.TemperatureC)
		hums = append(hums, r.HumidityPct)
		lats = append(lats, r.Latitude)
		lons = append(lons, r.Longitude)
	}

	if _, err := s.pool.Exec(ctx, updateDeviceLatestSQL, ids, times, seqs, temps, hums, lats, lons); err != nil {
		return fmt.Errorf("update device latest: %w", err)
	}
	return nil
}
