package db

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zeus-monitoring/backend/internal/geo"
)

// DeviceSnapshot represents a device paired with its latest sensor reading.
type DeviceSnapshot struct {
	ID           string    `json:"id"`
	DeviceType   *string   `json:"deviceType,omitempty"`
	LocationName string    `json:"locationName,omitempty"`
	Country      string    `json:"country,omitempty"`
	Latitude     *float32  `json:"lat,omitempty"`
	Longitude    *float32  `json:"lng,omitempty"`
	TemperatureC *float32  `json:"temperatureC,omitempty"`
	HumidityPct  *float32  `json:"humidityPct,omitempty"`
	Status       string    `json:"status"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// ReadingRecord represents a historical sensor reading joined with its device external ID.
type ReadingRecord struct {
	DeviceID     string    `json:"id"`
	Timestamp    time.Time `json:"updatedAt"`
	SequenceNo   int64     `json:"sequence_no"`
	TemperatureC float32   `json:"temperatureC"`
	HumidityPct  float32   `json:"humidityPct"`
	Latitude     *float32  `json:"lat,omitempty"`
	Longitude    *float32  `json:"lng,omitempty"`
	ReceivedAt   time.Time `json:"receivedAt"`
}

// QueryFilter holds optional filter and pagination parameters for REST queries.
type QueryFilter struct {
	DeviceIDs    []string
	Status       string
	ActiveWindow time.Duration
	MinTemp      *float32
	MaxTemp      *float32
	MinHumidity  *float32
	MaxHumidity  *float32
	MinLat       *float32
	MaxLat       *float32
	MinLng       *float32
	MaxLng       *float32
	From         *time.Time
	To           *time.Time
	Limit        int
	Offset       int
}

// QueryStore defines read-only query operations for devices and sensor readings.
type QueryStore interface {
	ListDevices(ctx context.Context, filter QueryFilter) ([]DeviceSnapshot, error)
	ListReadings(ctx context.Context, filter QueryFilter) ([]ReadingRecord, error)
}

func normalizeFilter(f QueryFilter) QueryFilter {
	if f.ActiveWindow <= 0 {
		f.ActiveWindow = 60 * time.Second
	}
	if f.Limit <= 0 {
		f.Limit = 100
	} else if f.Limit > 1000 {
		f.Limit = 1000
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	return f
}

// ListDevices returns devices with their latest sensor reading matching filter.
func (s *TimescaleStore) ListDevices(ctx context.Context, filter QueryFilter) ([]DeviceSnapshot, error) {
	f := normalizeFilter(filter)

	args := []any{f.ActiveWindow.Milliseconds()}
	var devWhere []string
	var where []string

	if len(f.DeviceIDs) > 0 {
		args = append(args, f.DeviceIDs)
		devWhere = append(devWhere, fmt.Sprintf("d.external_id = ANY($%d::text[])", len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		where = append(where, fmt.Sprintf("status = $%d", len(args)))
	}
	where, args = appendMetricFilters(where, args, metricColumns{
		temp: "temperature_c",
		hum:  "humidity_pct",
		lat:  "latitude",
		lng:  "longitude",
		ts:   "updated_at",
	}, f)

	devWhereSQL := ""
	if len(devWhere) > 0 {
		devWhereSQL = "WHERE " + strings.Join(devWhere, " AND ")
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	args = append(args, f.Limit, f.Offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	var cteSQL string
	if f.From == nil && f.To == nil {
		// Fast path: read denormalized latest_* columns directly from devices.
		cteSQL = fmt.Sprintf(`
WITH latest_devices AS (
	SELECT
		d.external_id,
		d.device_type,
		d.latest_latitude AS latitude,
		d.latest_longitude AS longitude,
		d.latest_temperature_c AS temperature_c,
		d.latest_humidity_pct AS humidity_pct,
		CASE
			WHEN d.latest_time IS NOT NULL AND COALESCE(d.latest_received_at, d.latest_time) >= NOW() - ($1::bigint * INTERVAL '1 millisecond')
				THEN 'active'
			ELSE 'offline'
		END AS status,
		COALESCE(d.latest_time, d.registered_at) AS updated_at
	FROM devices d
	%s
)`, devWhereSQL)
	} else {
		var latWhere []string
		latWhere = append(latWhere, "r.device_id = d.id")
		if f.From != nil {
			args = append(args, *f.From)
			latWhere = append(latWhere, fmt.Sprintf("r.time >= $%d", len(args)))
		}
		if f.To != nil {
			args = append(args, *f.To)
			latWhere = append(latWhere, fmt.Sprintf("r.time <= $%d", len(args)))
		}
		cteSQL = fmt.Sprintf(`
WITH latest_devices AS (
	SELECT
		d.external_id,
		d.device_type,
		lr.latitude,
		lr.longitude,
		lr.temperature_c,
		lr.humidity_pct,
		CASE
			WHEN lr.time IS NOT NULL AND COALESCE(lr.received_at, lr.time) >= NOW() - ($1::bigint * INTERVAL '1 millisecond')
				THEN 'active'
			ELSE 'offline'
		END AS status,
		COALESCE(lr.time, d.registered_at) AS updated_at
	FROM devices d
	LEFT JOIN LATERAL (
		SELECT time, temperature_c, humidity_pct, latitude, longitude, received_at
		FROM sensor_readings r
		WHERE %s
		ORDER BY time DESC, sequence_no DESC
		LIMIT 1
	) lr ON TRUE
	%s
)`, strings.Join(latWhere, " AND "), devWhereSQL)
	}

	query := fmt.Sprintf(`
%s
SELECT
	external_id,
	device_type,
	latitude,
	longitude,
	temperature_c,
	humidity_pct,
	status,
	updated_at
FROM latest_devices
%s
ORDER BY updated_at DESC, external_id ASC
LIMIT $%d OFFSET $%d
`, cteSQL, whereSQL, limitIdx, offsetIdx)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	devices := make([]DeviceSnapshot, 0, min(f.Limit, 100))
	for rows.Next() {
		var item DeviceSnapshot
		if err := rows.Scan(
			&item.ID,
			&item.DeviceType,
			&item.Latitude,
			&item.Longitude,
			&item.TemperatureC,
			&item.HumidityPct,
			&item.Status,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan device snapshot: %w", err)
		}
		if item.Latitude != nil && item.Longitude != nil {
			loc := geo.Resolve(*item.Latitude, *item.Longitude)
			item.LocationName = loc.LocationName
			item.Country = loc.Country
		}
		devices = append(devices, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate device snapshots: %w", err)
	}

	return devices, nil
}

// ListReadings returns historical sensor readings matching filter.
func (s *TimescaleStore) ListReadings(ctx context.Context, filter QueryFilter) ([]ReadingRecord, error) {
	f := normalizeFilter(filter)

	var args []any
	var where []string

	if len(f.DeviceIDs) > 0 {
		args = append(args, f.DeviceIDs)
		where = append(where, fmt.Sprintf("d.external_id = ANY($%d::text[])", len(args)))
	}
	where, args = appendMetricFilters(where, args, metricColumns{
		temp: "r.temperature_c",
		hum:  "r.humidity_pct",
		lat:  "r.latitude",
		lng:  "r.longitude",
		ts:   "r.time",
	}, f)

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = "WHERE " + strings.Join(where, " AND ")
	}

	args = append(args, f.Limit, f.Offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	query := fmt.Sprintf(`
SELECT
	d.external_id,
	r.time,
	r.sequence_no,
	r.temperature_c,
	r.humidity_pct,
	r.latitude,
	r.longitude,
	r.received_at
FROM sensor_readings r
JOIN devices d ON d.id = r.device_id
%s
ORDER BY r.time DESC, r.sequence_no DESC
LIMIT $%d OFFSET $%d
`, whereSQL, limitIdx, offsetIdx)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list readings: %w", err)
	}
	defer rows.Close()

	readings := make([]ReadingRecord, 0, min(f.Limit, 100))
	for rows.Next() {
		var item ReadingRecord
		if err := rows.Scan(
			&item.DeviceID,
			&item.Timestamp,
			&item.SequenceNo,
			&item.TemperatureC,
			&item.HumidityPct,
			&item.Latitude,
			&item.Longitude,
			&item.ReceivedAt,
		); err != nil {
			return nil, fmt.Errorf("scan reading record: %w", err)
		}
		readings = append(readings, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reading records: %w", err)
	}

	return readings, nil
}

type metricColumns struct {
	temp string
	hum  string
	lat  string
	lng  string
	ts   string
}

func appendMetricFilters(where []string, args []any, cols metricColumns, f QueryFilter) ([]string, []any) {
	if f.MinTemp != nil {
		args = append(args, *f.MinTemp)
		where = append(where, fmt.Sprintf("%s >= $%d", cols.temp, len(args)))
	}
	if f.MaxTemp != nil {
		args = append(args, *f.MaxTemp)
		where = append(where, fmt.Sprintf("%s <= $%d", cols.temp, len(args)))
	}
	if f.MinHumidity != nil {
		args = append(args, *f.MinHumidity)
		where = append(where, fmt.Sprintf("%s >= $%d", cols.hum, len(args)))
	}
	if f.MaxHumidity != nil {
		args = append(args, *f.MaxHumidity)
		where = append(where, fmt.Sprintf("%s <= $%d", cols.hum, len(args)))
	}
	if f.MinLat != nil {
		args = append(args, *f.MinLat)
		where = append(where, fmt.Sprintf("%s >= $%d", cols.lat, len(args)))
	}
	if f.MaxLat != nil {
		args = append(args, *f.MaxLat)
		where = append(where, fmt.Sprintf("%s <= $%d", cols.lat, len(args)))
	}
	if f.MinLng != nil {
		args = append(args, *f.MinLng)
		where = append(where, fmt.Sprintf("%s >= $%d", cols.lng, len(args)))
	}
	if f.MaxLng != nil {
		args = append(args, *f.MaxLng)
		where = append(where, fmt.Sprintf("%s <= $%d", cols.lng, len(args)))
	}
	if f.From != nil {
		args = append(args, *f.From)
		where = append(where, fmt.Sprintf("%s >= $%d", cols.ts, len(args)))
	}
	if f.To != nil {
		args = append(args, *f.To)
		where = append(where, fmt.Sprintf("%s <= $%d", cols.ts, len(args)))
	}
	return where, args
}
