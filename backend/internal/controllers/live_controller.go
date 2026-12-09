package controllers

import (
	"fmt"
	"net/http"
	"time"

	json "github.com/goccy/go-json"
	"github.com/zeus-monitoring/backend/internal/live"
	"github.com/zeus-monitoring/backend/internal/utils"
)

// LiveController pushes real-time sensor readings to clients over Server-Sent Events (SSE).
type LiveController struct {
	hub               *live.Hub
	keepaliveInterval time.Duration
	coalesceInterval  time.Duration
}

// NewLiveController constructs a LiveController backed by the given live.Hub.
func NewLiveController(hub *live.Hub) *LiveController {
	return &LiveController{
		hub:               hub,
		keepaliveInterval: 15 * time.Second,
		coalesceInterval:  250 * time.Millisecond,
	}
}

// Stream handles GET /live and GET /api/live using Server-Sent Events.
func (c *LiveController) Stream(w http.ResponseWriter, r *http.Request) {
	if c.hub == nil {
		utils.WriteError(w, http.StatusServiceUnavailable, "live stream unavailable")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		utils.WriteError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	q := r.URL.Query()
	minTemp, err := parseOptionalFloat32(q, "min_temp")
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	maxTemp, err := parseOptionalFloat32(q, "max_temp")
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	deviceList := parseDeviceIDs(q["device_id"])
	var deviceSet map[string]struct{}
	if len(deviceList) > 0 {
		deviceSet = make(map[string]struct{}, len(deviceList))
		for _, id := range deviceList {
			deviceSet[id] = struct{}{}
		}
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsubscribe := c.hub.Subscribe(live.Filter{
		DeviceIDs: deviceSet,
		MinTemp:   minTemp,
		MaxTemp:   maxTemp,
	})
	defer unsubscribe()

	_, _ = fmt.Fprint(w, "event: connected\ndata: {\"status\":\"connected\"}\n\n")
	flusher.Flush()

	flushTicker := time.NewTicker(c.coalesceInterval)
	defer flushTicker.Stop()

	keepaliveTicker := time.NewTicker(c.keepaliveInterval)
	defer keepaliveTicker.Stop()

	pending := make(map[string]live.LiveReading)
	var batch []live.LiveReading

	flushPending := func() {
		if len(pending) == 0 {
			return
		}
		batch = batch[:0]
		if cap(batch) < len(pending) {
			batch = make([]live.LiveReading, 0, len(pending))
		}
		for _, r := range pending {
			batch = append(batch, r)
		}
		clear(pending)

		payload, err := json.Marshal(batch)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "event: readings\ndata: %s\n\n", payload)
		flusher.Flush()
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case reading, ok := <-ch:
			if !ok {
				flushPending()
				return
			}
			pending[reading.DeviceID] = reading
		case <-flushTicker.C:
			flushPending()
		case <-keepaliveTicker.C:
			_, _ = fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}
