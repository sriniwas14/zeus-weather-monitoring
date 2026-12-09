package ingestor

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	json "github.com/goccy/go-json"
	"github.com/zeus-monitoring/backend/internal/db"
	"github.com/zeus-monitoring/backend/internal/geo"
	"github.com/zeus-monitoring/backend/internal/live"
	"github.com/zeus-monitoring/backend/internal/models"
)

// LivePublisher receives flushed batches for real-time fan-out (e.g. SSE).
type LivePublisher interface {
	Publish(readings []live.LiveReading)
}

// LocationPayload represents the nested location object in a temperature MQTT message.
type LocationPayload struct {
	Latitude  *float32 `json:"latitude"`
	Longitude *float32 `json:"longitude"`
}

// TemperaturePayload represents the JSON payload published on the MQTT temperature topic.
type TemperaturePayload struct {
	DeviceID     string           `json:"device_id"`
	Timestamp    time.Time        `json:"timestamp"`
	SequenceNo   int64            `json:"sequence_no,omitempty"`
	TemperatureC *float32         `json:"temperature_c"`
	HumidityPct  *float32         `json:"humidity_pct"`
	Location     *LocationPayload `json:"location,omitempty"`
}

// Options configures the TemperatureIngestor worker pool and batching behavior.
type Options struct {
	Workers       int
	QueueSize     int
	BatchSize     int
	FlushInterval time.Duration
	WriteTimeout  time.Duration
	LivePublisher LivePublisher
}

func (o Options) withDefaults() Options {
	if o.Workers <= 0 {
		o.Workers = 4
	}
	if o.QueueSize <= 0 {
		o.QueueSize = 4096
	}
	if o.BatchSize <= 0 {
		o.BatchSize = 500
	}
	if o.FlushInterval <= 0 {
		o.FlushInterval = 200 * time.Millisecond
	}
	if o.WriteTimeout <= 0 {
		o.WriteTimeout = 5 * time.Second
	}
	return o
}

// Stats holds atomic counters for ingestor observability.
type Stats struct {
	Received    int64
	Ingested    int64
	Dropped     int64
	ParseErrors int64
	DBErrors    int64
}

type parsedReading struct {
	externalID string
	reading    models.SensorReading
}

// TemperatureIngestor decouples MQTT message delivery from batched TimescaleDB persistence.
type TemperatureIngestor struct {
	store  db.ReadingStore
	logger *slog.Logger
	opts   Options

	queue   chan *[]byte
	bufPool sync.Pool

	mu     sync.RWMutex
	closed bool

	cacheMu     sync.RWMutex
	deviceCache map[string]int64

	wg sync.WaitGroup

	received    atomic.Int64
	ingested    atomic.Int64
	dropped     atomic.Int64
	parseErrors atomic.Int64
	dbErrors    atomic.Int64
}

// NewTemperatureIngestor creates a TemperatureIngestor with the given store, logger, and options.
func NewTemperatureIngestor(store db.ReadingStore, logger *slog.Logger, opts Options) *TemperatureIngestor {
	o := opts.withDefaults()
	if logger == nil {
		logger = slog.Default()
	}

	return &TemperatureIngestor{
		store:       store,
		logger:      logger,
		opts:        o,
		queue:       make(chan *[]byte, o.QueueSize),
		deviceCache: make(map[string]int64),
		bufPool: sync.Pool{
			New: func() any {
				b := make([]byte, 0, 256)
				return &b
			},
		},
	}
}

// Start pre-warms the device ID cache and launches the worker pool.
// Workers run until Stop is called and the queue is drained.
func (i *TemperatureIngestor) Start() {
	ctx, cancel := context.WithTimeout(context.Background(), i.opts.WriteTimeout)
	if existing, err := i.store.LoadAllDeviceIDs(ctx); err != nil {
		i.logger.Warn("failed to pre-warm device cache", "error", err)
	} else if len(existing) > 0 {
		i.cacheMu.Lock()
		for extID, id := range existing {
			i.deviceCache[extID] = id
		}
		i.cacheMu.Unlock()
	}
	cancel()

	for w := 0; w < i.opts.Workers; w++ {
		i.wg.Add(1)
		go i.runWorker(w)
	}
}

// Enqueue copies payload and submits it non-blockingly to the ingest queue.
// Returns false if the ingestor is stopped or the queue is full.
func (i *TemperatureIngestor) Enqueue(payload []byte) bool {
	i.received.Add(1)

	i.mu.RLock()
	defer i.mu.RUnlock()

	if i.closed {
		i.dropped.Add(1)
		return false
	}

	buf := i.bufPool.Get().(*[]byte)
	*buf = append((*buf)[:0], payload...)

	select {
	case i.queue <- buf:
		return true
	default:
		if cap(*buf) <= 4096 {
			i.bufPool.Put(buf)
		}
		dropped := i.dropped.Add(1)
		if dropped == 1 || dropped%100 == 0 {
			i.logger.Warn("temperature ingest queue full, dropping message", "dropped_total", dropped, "queue_size", i.opts.QueueSize)
		}
		return false
	}
}

// Stop closes the ingest queue and waits for all workers to flush remaining batches.
func (i *TemperatureIngestor) Stop(ctx context.Context) error {
	i.mu.Lock()
	if !i.closed {
		i.closed = true
		close(i.queue)
	}
	i.mu.Unlock()

	done := make(chan struct{})
	go func() {
		i.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Stats returns a point-in-time snapshot of ingestor counters.
func (i *TemperatureIngestor) Stats() Stats {
	return Stats{
		Received:    i.received.Load(),
		Ingested:    i.ingested.Load(),
		Dropped:     i.dropped.Load(),
		ParseErrors: i.parseErrors.Load(),
		DBErrors:    i.dbErrors.Load(),
	}
}

func (i *TemperatureIngestor) runWorker(_ int) {
	defer i.wg.Done()

	ticker := time.NewTicker(i.opts.FlushInterval)
	defer ticker.Stop()

	batch := make([]parsedReading, 0, i.opts.BatchSize)

	flushBatch := func() {
		if len(batch) == 0 {
			return
		}
		i.flush(batch)
		batch = batch[:0]
	}

	for {
		select {
		case msg, ok := <-i.queue:
			if !ok {
				flushBatch()
				return
			}

			item, err := parseTemperaturePayload(*msg)
			if cap(*msg) <= 4096 {
				i.bufPool.Put(msg)
			}
			if err != nil {
				i.parseErrors.Add(1)
				i.logger.Warn("invalid temperature payload", "error", err)
				continue
			}

			batch = append(batch, item)
			if len(batch) >= i.opts.BatchSize {
				flushBatch()
			}
		case <-ticker.C:
			flushBatch()
		}
	}
}

func (i *TemperatureIngestor) flush(batch []parsedReading) {
	ctx, cancel := context.WithTimeout(context.Background(), i.opts.WriteTimeout)
	defer cancel()

	if err := i.ensureDeviceIDs(ctx, batch); err != nil {
		i.dbErrors.Add(1)
		i.logger.Error("failed to resolve device ids", "batch_size", len(batch), "error", err)
		return
	}

	readings := make([]models.SensorReading, 0, len(batch))
	var liveReadings []live.LiveReading
	if i.opts.LivePublisher != nil {
		liveReadings = make([]live.LiveReading, 0, len(batch))
	}

	i.cacheMu.RLock()
	for _, item := range batch {
		devID, ok := i.deviceCache[item.externalID]
		if !ok {
			i.dbErrors.Add(1)
			i.logger.Error("missing resolved device id", "external_id", item.externalID)
			continue
		}
		r := item.reading
		r.DeviceID = devID
		readings = append(readings, r)
		if i.opts.LivePublisher != nil {
			lr := live.LiveReading{
				DeviceID:     item.externalID,
				Timestamp:    r.Time,
				SequenceNo:   r.SequenceNo,
				TemperatureC: r.TemperatureC,
				HumidityPct:  r.HumidityPct,
				Latitude:     r.Latitude,
				Longitude:    r.Longitude,
				Status:       "active",
			}
			if r.Latitude != nil && r.Longitude != nil {
				loc := geo.Resolve(*r.Latitude, *r.Longitude)
				lr.LocationName = loc.LocationName
				lr.Country = loc.Country
			}
			liveReadings = append(liveReadings, lr)
		}
	}
	i.cacheMu.RUnlock()

	if len(readings) == 0 {
		return
	}

	if err := i.store.InsertReadingsBatch(ctx, readings); err != nil {
		i.dbErrors.Add(1)
		i.logger.Error("failed to insert sensor readings batch", "batch_size", len(readings), "error", err)
		return
	}

	i.ingested.Add(int64(len(readings)))
	if i.opts.LivePublisher != nil && len(liveReadings) > 0 {
		i.opts.LivePublisher.Publish(liveReadings)
	}
}

func (i *TemperatureIngestor) ensureDeviceIDs(ctx context.Context, batch []parsedReading) error {
	var missing []string
	seen := make(map[string]struct{})

	i.cacheMu.RLock()
	for _, item := range batch {
		if _, ok := i.deviceCache[item.externalID]; ok {
			continue
		}
		if _, already := seen[item.externalID]; !already {
			seen[item.externalID] = struct{}{}
			missing = append(missing, item.externalID)
		}
	}
	i.cacheMu.RUnlock()

	if len(missing) == 0 {
		return nil
	}

	resolved, err := i.store.ResolveDevices(ctx, missing)
	if err != nil {
		return err
	}

	i.cacheMu.Lock()
	for extID, id := range resolved {
		i.deviceCache[extID] = id
	}
	i.cacheMu.Unlock()

	return nil
}

func parseTemperaturePayload(raw []byte) (parsedReading, error) {
	var p TemperaturePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return parsedReading{}, err
	}

	extID := strings.TrimSpace(p.DeviceID)
	if extID == "" {
		return parsedReading{}, errors.New("device_id is required")
	}
	if p.TemperatureC == nil {
		return parsedReading{}, errors.New("temperature_c is required")
	}
	if p.HumidityPct == nil {
		return parsedReading{}, errors.New("humidity_pct is required")
	}

	readingTime := time.Now().UTC()
	if !p.Timestamp.IsZero() {
		readingTime = p.Timestamp.UTC()
	}

	seqNo := p.SequenceNo

	var lat, lon *float32
	if p.Location != nil {
		lat = p.Location.Latitude
		lon = p.Location.Longitude
	}

	return parsedReading{
		externalID: extID,
		reading: models.SensorReading{
			Time:         readingTime,
			SequenceNo:   seqNo,
			TemperatureC: *p.TemperatureC,
			HumidityPct:  *p.HumidityPct,
			Latitude:     lat,
			Longitude:    lon,
		},
	}, nil
}
