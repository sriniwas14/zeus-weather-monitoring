package ingestor_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zeus-monitoring/backend/internal/ingestor"
	"github.com/zeus-monitoring/backend/internal/models"
)

type mockReadingStore struct {
	mu           sync.Mutex
	nextID       int64
	devices      map[string]int64
	resolveCalls atomic.Int64
	insertCalls  atomic.Int64
	readings     []models.SensorReading
	insertErr    error
}

func newMockReadingStore() *mockReadingStore {
	return &mockReadingStore{
		nextID:  1,
		devices: make(map[string]int64),
	}
}

func (m *mockReadingStore) LoadAllDeviceIDs(_ context.Context) (map[string]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]int64, len(m.devices))
	for k, v := range m.devices {
		out[k] = v
	}
	return out, nil
}

func (m *mockReadingStore) ResolveDevices(_ context.Context, externalIDs []string) (map[string]int64, error) {
	m.resolveCalls.Add(1)
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make(map[string]int64, len(externalIDs))
	for _, extID := range externalIDs {
		id, ok := m.devices[extID]
		if !ok {
			id = m.nextID
			m.nextID++
			m.devices[extID] = id
		}
		out[extID] = id
	}
	return out, nil
}

func (m *mockReadingStore) InsertReadingsBatch(_ context.Context, readings []models.SensorReading) error {
	m.insertCalls.Add(1)
	if m.insertErr != nil {
		return m.insertErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.readings = append(m.readings, readings...)
	return nil
}

func (m *mockReadingStore) allReadings() []models.SensorReading {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.SensorReading, len(m.readings))
	copy(out, m.readings)
	return out
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestIngestorParsesPayloadAndFlushesOnBatchSize(t *testing.T) {
	store := newMockReadingStore()
	ing := ingestor.NewTemperatureIngestor(store, discardLogger(), ingestor.Options{
		Workers:       1,
		QueueSize:     32,
		BatchSize:     2,
		FlushInterval: 5 * time.Second,
	})
	ing.Start()

	payload1 := []byte(`{
		"device_id": "sensor-001",
		"timestamp": "2026-12-01T09:15:00Z",
		"temperature_c": 24.6,
		"humidity_pct": 58.2,
		"location": {
			"latitude": 12.9716,
			"longitude": 77.5946
		}
	}`)
	payload2 := []byte(`{
		"device_id": "sensor-001",
		"timestamp": "2026-12-01T09:16:00Z",
		"sequence_no": 7,
		"temperature_c": 25.1,
		"humidity_pct": 57.0
	}`)

	if !ing.Enqueue(payload1) || !ing.Enqueue(payload2) {
		t.Fatal("expected enqueue to succeed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := ing.Stop(ctx); err != nil {
		t.Fatalf("stop failed: %v", err)
	}

	stats := ing.Stats()
	if stats.Received != 2 || stats.Ingested != 2 || stats.Dropped != 0 || stats.ParseErrors != 0 || stats.DBErrors != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	got := store.allReadings()
	if len(got) != 2 {
		t.Fatalf("expected 2 readings, got %d", len(got))
	}
	if got[0].DeviceID != 1 || got[0].SequenceNo != 0 || got[0].TemperatureC != 24.6 || got[0].HumidityPct != 58.2 {
		t.Fatalf("unexpected first reading: %+v", got[0])
	}
	if got[0].Latitude == nil || *got[0].Latitude != float32(12.9716) || got[0].Longitude == nil || *got[0].Longitude != float32(77.5946) {
		t.Fatalf("unexpected first reading location: lat=%v lon=%v", got[0].Latitude, got[0].Longitude)
	}
	if got[1].DeviceID != 1 || got[1].SequenceNo != 7 || got[1].Latitude != nil || got[1].Longitude != nil {
		t.Fatalf("unexpected second reading: %+v", got[1])
	}
}

func TestIngestorFlushesOnTimerAndCachesDeviceIDs(t *testing.T) {
	store := newMockReadingStore()
	ing := ingestor.NewTemperatureIngestor(store, discardLogger(), ingestor.Options{
		Workers:       1,
		QueueSize:     32,
		BatchSize:     100,
		FlushInterval: 30 * time.Millisecond,
	})
	ing.Start()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = ing.Stop(ctx)
	}()

	p1 := []byte(`{"device_id":"sensor-001","timestamp":"2026-12-01T09:15:00Z","temperature_c":20.0,"humidity_pct":50.0}`)
	p2 := []byte(`{"device_id":"sensor-001","timestamp":"2026-12-01T09:16:00Z","temperature_c":21.0,"humidity_pct":51.0}`)

	if !ing.Enqueue(p1) {
		t.Fatal("enqueue p1 failed")
	}

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if ing.Stats().Ingested == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if ing.Stats().Ingested != 1 {
		t.Fatalf("expected timer flush of 1 reading, got %+v", ing.Stats())
	}

	if !ing.Enqueue(p2) {
		t.Fatal("enqueue p2 failed")
	}
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if ing.Stats().Ingested == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if ing.Stats().Ingested != 2 {
		t.Fatalf("expected timer flush of 2nd reading, got %+v", ing.Stats())
	}

	if calls := store.resolveCalls.Load(); calls != 1 {
		t.Fatalf("expected 1 ResolveDevices call due to cache hit, got %d", calls)
	}
}

func TestIngestorHandlesParseErrorsAndDBErrors(t *testing.T) {
	store := newMockReadingStore()
	store.insertErr = errors.New("db unavailable")

	ing := ingestor.NewTemperatureIngestor(store, discardLogger(), ingestor.Options{
		Workers:       1,
		QueueSize:     16,
		BatchSize:     10,
		FlushInterval: 20 * time.Millisecond,
	})
	ing.Start()

	ing.Enqueue([]byte(`not-json`))
	ing.Enqueue([]byte(`{"device_id":"","temperature_c":20,"humidity_pct":50}`))
	ing.Enqueue([]byte(`{"device_id":"sensor-001","humidity_pct":50}`))
	ing.Enqueue([]byte(`{"device_id":"sensor-001","temperature_c":20,"humidity_pct":50}`))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := ing.Stop(ctx); err != nil {
		t.Fatalf("stop failed: %v", err)
	}

	stats := ing.Stats()
	if stats.ParseErrors != 3 || stats.DBErrors != 1 || stats.Ingested != 0 {
		t.Fatalf("unexpected error stats: %+v", stats)
	}
}

func TestIngestorDropsWhenQueueFull(t *testing.T) {
	store := newMockReadingStore()
	ing := ingestor.NewTemperatureIngestor(store, discardLogger(), ingestor.Options{
		Workers:   1,
		QueueSize: 1,
		BatchSize: 10,
	})
	// Do not start workers so the queue stays full.
	p := []byte(`{"device_id":"sensor-001","temperature_c":20,"humidity_pct":50}`)

	if !ing.Enqueue(p) {
		t.Fatal("expected first enqueue to succeed")
	}
	if ing.Enqueue(p) {
		t.Fatal("expected second enqueue to drop when queue is full")
	}
	if got := ing.Stats().Dropped; got != 1 {
		t.Fatalf("expected Dropped=1, got %d", got)
	}
}

func BenchmarkIngestorEnqueueAndFlush(b *testing.B) {
	store := newMockReadingStore()
	ing := ingestor.NewTemperatureIngestor(store, discardLogger(), ingestor.Options{
		Workers:       4,
		QueueSize:     8192,
		BatchSize:     500,
		FlushInterval: 50 * time.Millisecond,
	})
	ing.Start()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = ing.Stop(ctx)
	}()

	payload := []byte(`{"device_id":"sim-1","timestamp":"2026-12-09T18:00:00Z","sequence_no":1,"temperature_c":22.5,"humidity_pct":55.2,"location":{"latitude":12.9716,"longitude":77.5946}}`)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for !ing.Enqueue(payload) {
			time.Sleep(50 * time.Microsecond)
		}
	}
}
