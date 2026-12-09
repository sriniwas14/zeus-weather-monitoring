package live

import (
	"sync"
	"time"
)

// LiveReading represents a real-time sensor reading pushed to SSE clients.
type LiveReading struct {
	DeviceID     string    `json:"id"`
	LocationName string    `json:"locationName,omitempty"`
	Country      string    `json:"country,omitempty"`
	Timestamp    time.Time `json:"updatedAt"`
	SequenceNo   int64     `json:"sequence_no"`
	TemperatureC float32   `json:"temperatureC"`
	HumidityPct  float32   `json:"humidityPct"`
	Latitude     *float32  `json:"lat,omitempty"`
	Longitude    *float32  `json:"lng,omitempty"`
	Status       string    `json:"status"`
}

// Filter restricts which readings are delivered to a specific SSE subscriber.
type Filter struct {
	DeviceIDs map[string]struct{}
	MinTemp   *float32
	MaxTemp   *float32
}

func (f Filter) matches(r LiveReading) bool {
	if len(f.DeviceIDs) > 0 {
		if _, ok := f.DeviceIDs[r.DeviceID]; !ok {
			return false
		}
	}
	if f.MinTemp != nil && r.TemperatureC < *f.MinTemp {
		return false
	}
	if f.MaxTemp != nil && r.TemperatureC > *f.MaxTemp {
		return false
	}
	return true
}

type subscriber struct {
	ch     chan LiveReading
	filter Filter
}

// Hub fans out ingested sensor readings to connected SSE subscribers without blocking.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[uint64]*subscriber
	nextID      uint64
	bufferSize  int
}

// NewHub creates a Hub with a per-subscriber channel buffer of 128 readings.
func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[uint64]*subscriber),
		bufferSize:  128,
	}
}

// Subscribe registers a new SSE subscriber and returns its read-only channel and cleanup function.
func (h *Hub) Subscribe(filter Filter) (<-chan LiveReading, func()) {
	h.mu.Lock()
	h.nextID++
	id := h.nextID
	sub := &subscriber{
		ch:     make(chan LiveReading, h.bufferSize),
		filter: filter,
	}
	h.subscribers[id] = sub
	h.mu.Unlock()

	var once sync.Once
	unsubscribe := func() {
		once.Do(func() {
			h.mu.Lock()
			if s, ok := h.subscribers[id]; ok {
				delete(h.subscribers, id)
				close(s.ch)
			}
			h.mu.Unlock()
		})
	}

	return sub.ch, unsubscribe
}

// Publish sends a batch of readings to all matching subscribers, dropping if a client's buffer is full.
func (h *Hub) Publish(readings []LiveReading) {
	if len(readings) == 0 {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	if len(h.subscribers) == 0 {
		return
	}

	for _, sub := range h.subscribers {
		for _, r := range readings {
			if !sub.filter.matches(r) {
				continue
			}
			select {
			case sub.ch <- r:
			default:
				// Slow client: drop frame rather than blocking ingestor.
			}
		}
	}
}
