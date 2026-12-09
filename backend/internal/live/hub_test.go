package live_test

import (
	"testing"
	"time"

	"github.com/zeus-monitoring/backend/internal/live"
)

func TestHubBroadcastAndFilter(t *testing.T) {
	hub := live.NewHub()

	minTemp := float32(20.0)
	chFiltered, unsubFiltered := hub.Subscribe(live.Filter{
		DeviceIDs: map[string]struct{}{"sim-1": {}},
		MinTemp:   &minTemp,
	})
	defer unsubFiltered()

	chAll, unsubAll := hub.Subscribe(live.Filter{})
	defer unsubAll()

	now := time.Now().UTC()
	hub.Publish([]live.LiveReading{
		{DeviceID: "sim-1", Timestamp: now, TemperatureC: 18.0, Status: "active"},
		{DeviceID: "sim-2", Timestamp: now, TemperatureC: 25.0, Status: "active"},
		{DeviceID: "sim-1", Timestamp: now, TemperatureC: 24.5, Status: "active"},
	})

	got := <-chFiltered
	if got.DeviceID != "sim-1" || got.TemperatureC != 24.5 {
		t.Fatalf("unexpected filtered reading: %+v", got)
	}
	select {
	case extra := <-chFiltered:
		t.Fatalf("expected no extra reading on filtered channel, got %+v", extra)
	default:
	}

	for i := 0; i < 3; i++ {
		select {
		case <-chAll:
		case <-time.After(time.Second):
			t.Fatalf("expected 3 readings on unfiltered channel, got %d", i)
		}
	}
}

func TestHubUnsubscribeClosesChannel(t *testing.T) {
	hub := live.NewHub()
	ch, unsub := hub.Subscribe(live.Filter{})
	unsub()
	unsub() // idempotent

	if _, ok := <-ch; ok {
		t.Fatal("expected channel to be closed after unsubscribe")
	}
}

func BenchmarkHubPublish(b *testing.B) {
	hub := live.NewHub()
	const numSubs = 16
	for i := 0; i < numSubs; i++ {
		ch, unsub := hub.Subscribe(live.Filter{})
		defer unsub()
		go func(c <-chan live.LiveReading) {
			for range c {
			}
		}(ch)
	}

	batch := make([]live.LiveReading, 100)
	now := time.Now().UTC()
	for i := range batch {
		batch[i] = live.LiveReading{
			DeviceID:     "sim-1",
			Timestamp:    now,
			TemperatureC: 22.5,
			HumidityPct:  50.0,
			Status:       "active",
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hub.Publish(batch)
	}
}
