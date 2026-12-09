package routes_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zeus-monitoring/backend/internal/controllers"
	"github.com/zeus-monitoring/backend/internal/db"
	"github.com/zeus-monitoring/backend/internal/live"
	"github.com/zeus-monitoring/backend/internal/routes"
)

type mockQueryStore struct {
	lastFilter db.QueryFilter
	devices    []db.DeviceSnapshot
	readings   []db.ReadingRecord
}

func (m *mockQueryStore) ListDevices(_ context.Context, filter db.QueryFilter) ([]db.DeviceSnapshot, error) {
	m.lastFilter = filter
	return m.devices, nil
}

func (m *mockQueryStore) ListReadings(_ context.Context, filter db.QueryFilter) ([]db.ReadingRecord, error) {
	m.lastFilter = filter
	return m.readings, nil
}

type mockOrderPublisher struct {
	lastDeviceID string
	lastEnabled  bool
	calls        int
}

func (m *mockOrderPublisher) PublishOrder(deviceID string, enabled bool) error {
	m.lastDeviceID = deviceID
	m.lastEnabled = enabled
	m.calls++
	return nil
}

func TestHealthRoute(t *testing.T) {
	mux := http.NewServeMux()
	healthCtrl := controllers.NewHealthController(nil)
	routes.Register(mux, healthCtrl, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("expected CORS header *, got %q", got)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %q", body["status"])
	}
	if body["database"] != "not_configured" {
		t.Fatalf("expected database=not_configured, got %q", body["database"])
	}
}

func TestDevicesAndReadingsRoutes(t *testing.T) {
	temp := float32(24.6)
	hum := float32(58.2)
	lat := float32(12.9716)
	lng := float32(77.5946)
	now := time.Now().UTC()

	store := &mockQueryStore{
		devices: []db.DeviceSnapshot{
			{
				ID:           "sensor-001",
				Latitude:     &lat,
				Longitude:    &lng,
				TemperatureC: &temp,
				HumidityPct:  &hum,
				Status:       "active",
				UpdatedAt:    now,
			},
		},
		readings: []db.ReadingRecord{
			{
				DeviceID:     "sensor-001",
				Timestamp:    now,
				SequenceNo:   1,
				TemperatureC: temp,
				HumidityPct:  hum,
				Latitude:     &lat,
				Longitude:    &lng,
				ReceivedAt:   now,
			},
		},
	}

	mux := http.NewServeMux()
	orderPub := &mockOrderPublisher{}
	routes.Register(mux, controllers.NewHealthController(nil), controllers.NewDevicesController(store, orderPub), nil)

	req := httptest.NewRequest(http.MethodGet, "/api/devices?device_id=sensor-001,sensor-002&status=active&min_temp=10&max_temp=30&min_lat=10&max_lat=20&limit=50", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(store.lastFilter.DeviceIDs) != 2 || store.lastFilter.Status != "active" || store.lastFilter.Limit != 50 {
		t.Fatalf("unexpected parsed filter: %+v", store.lastFilter)
	}
	if store.lastFilter.MinTemp == nil || *store.lastFilter.MinTemp != 10 {
		t.Fatalf("expected min_temp=10, got %v", store.lastFilter.MinTemp)
	}

	var devResp struct {
		Devices []db.DeviceSnapshot `json:"devices"`
		Count   int                 `json:"count"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&devResp); err != nil {
		t.Fatalf("decode devices: %v", err)
	}
	if devResp.Count != 1 || devResp.Devices[0].ID != "sensor-001" {
		t.Fatalf("unexpected devices response: %+v", devResp)
	}

	// Verify /readings and invalid filter validation.
	reqReadings := httptest.NewRequest(http.MethodGet, "/readings?from=2026-12-01T00:00:00Z&limit=25", nil)
	recReadings := httptest.NewRecorder()
	mux.ServeHTTP(recReadings, reqReadings)
	if recReadings.Code != http.StatusOK {
		t.Fatalf("expected 200 for /readings, got %d", recReadings.Code)
	}

	reqBad := httptest.NewRequest(http.MethodGet, "/devices?status=unknown", nil)
	recBad := httptest.NewRecorder()
	mux.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", recBad.Code)
	}

	reqPower := httptest.NewRequest(http.MethodPost, "/api/devices/sim-1/power", strings.NewReader(`{"enabled":false}`))
	recPower := httptest.NewRecorder()
	mux.ServeHTTP(recPower, reqPower)
	if recPower.Code != http.StatusOK {
		t.Fatalf("expected 200 for power toggle, got %d: %s", recPower.Code, recPower.Body.String())
	}
	if orderPub.calls != 1 || orderPub.lastDeviceID != "sim-1" || orderPub.lastEnabled {
		t.Fatalf("unexpected order publish call: %+v", orderPub)
	}

	reqPowerBad := httptest.NewRequest(http.MethodPost, "/api/devices/sim-1/power", strings.NewReader(`{}`))
	recPowerBad := httptest.NewRecorder()
	mux.ServeHTTP(recPowerBad, reqPowerBad)
	if recPowerBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing enabled, got %d", recPowerBad.Code)
	}
}

func TestLiveSSERoute(t *testing.T) {
	hub := live.NewHub()
	mux := http.NewServeMux()
	routes.Register(mux, nil, nil, controllers.NewLiveController(hub))

	srv := httptest.NewServer(mux)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/live?device_id=sensor-001", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("connect sse: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream, got %q", ct)
	}

	reader := bufio.NewReader(resp.Body)
	// Read initial connected event.
	for i := 0; i < 3; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read connected event: %v", err)
		}
		if strings.HasPrefix(line, "data:") && !strings.Contains(line, "connected") {
			t.Fatalf("expected connected data line, got %q", line)
		}
	}

	hub.Publish([]live.LiveReading{
		{
			DeviceID:     "sensor-001",
			Timestamp:    time.Now().UTC(),
			SequenceNo:   1,
			TemperatureC: 24.6,
			HumidityPct:  58.2,
			Status:       "active",
		},
	})

	var gotReading bool
	for i := 0; i < 10; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read sse reading: %v", err)
		}
		if strings.HasPrefix(line, "data:") && strings.Contains(line, `"id":"sensor-001"`) {
			gotReading = true
			break
		}
	}
	if !gotReading {
		t.Fatal("did not receive live reading over SSE")
	}
}
