package controllers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/zeus-monitoring/backend/internal/db"
	"github.com/zeus-monitoring/backend/internal/utils"
)

// DevicesController serves REST queries for device snapshots and historical sensor readings.
type DevicesController struct {
	store db.QueryStore
}

// NewDevicesController constructs a DevicesController.
func NewDevicesController(store db.QueryStore) *DevicesController {
	return &DevicesController{store: store}
}

// ListDevices handles GET /devices and GET /api/devices.
func (c *DevicesController) ListDevices(w http.ResponseWriter, r *http.Request) {
	if c.store == nil {
		utils.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	filter, err := parseQueryFilter(r.URL.Query())
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	devices, err := c.store.ListDevices(ctx, filter)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to query devices")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"devices": devices,
		"count":   len(devices),
	})
}

// ListReadings handles GET /readings and GET /api/readings.
func (c *DevicesController) ListReadings(w http.ResponseWriter, r *http.Request) {
	if c.store == nil {
		utils.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}

	filter, err := parseQueryFilter(r.URL.Query())
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	readings, err := c.store.ListReadings(ctx, filter)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to query readings")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]any{
		"readings": readings,
		"count":    len(readings),
	})
}

func parseQueryFilter(q url.Values) (db.QueryFilter, error) {
	var f db.QueryFilter

	f.DeviceIDs = parseDeviceIDs(q["device_id"])

	if status := strings.TrimSpace(strings.ToLower(q.Get("status"))); status != "" {
		if status != "active" && status != "offline" {
			return f, fmt.Errorf("invalid status %q: must be active or offline", status)
		}
		f.Status = status
	}

	if raw := strings.TrimSpace(q.Get("active_window")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return f, fmt.Errorf("invalid active_window %q", raw)
		}
		f.ActiveWindow = d
	}

	var err error
	if f.MinTemp, err = parseOptionalFloat32(q, "min_temp"); err != nil {
		return f, err
	}
	if f.MaxTemp, err = parseOptionalFloat32(q, "max_temp"); err != nil {
		return f, err
	}
	if f.MinHumidity, err = parseOptionalFloat32(q, "min_humidity"); err != nil {
		return f, err
	}
	if f.MaxHumidity, err = parseOptionalFloat32(q, "max_humidity"); err != nil {
		return f, err
	}
	if f.MinLat, err = parseOptionalFloat32(q, "min_lat"); err != nil {
		return f, err
	}
	if f.MaxLat, err = parseOptionalFloat32(q, "max_lat"); err != nil {
		return f, err
	}
	if f.MinLng, err = parseOptionalFloat32(q, "min_lng"); err != nil {
		return f, err
	}
	if f.MaxLng, err = parseOptionalFloat32(q, "max_lng"); err != nil {
		return f, err
	}
	if f.From, err = parseOptionalTime(q, "from"); err != nil {
		return f, err
	}
	if f.To, err = parseOptionalTime(q, "to"); err != nil {
		return f, err
	}

	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			return f, fmt.Errorf("invalid limit %q", raw)
		}
		f.Limit = v
	}
	if raw := strings.TrimSpace(q.Get("offset")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return f, fmt.Errorf("invalid offset %q", raw)
		}
		f.Offset = v
	}

	return f, nil
}

func parseDeviceIDs(values []string) []string {
	var out []string
	seen := make(map[string]struct{})
	for _, raw := range values {
		for _, part := range strings.Split(raw, ",") {
			id := strings.TrimSpace(part)
			if id == "" {
				continue
			}
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				out = append(out, id)
			}
		}
	}
	return out
}

func parseOptionalFloat32(q url.Values, key string) (*float32, error) {
	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(raw, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid %s %q", key, raw)
	}
	f := float32(v)
	return &f, nil
}

func parseOptionalTime(q url.Values, key string) (*time.Time, error) {
	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, fmt.Errorf("invalid %s %q: expected RFC3339", key, raw)
	}
	utc := t.UTC()
	return &utc, nil
}
