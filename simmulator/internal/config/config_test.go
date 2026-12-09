package config_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/zeus-monitoring/simmulator/internal/config"
)

func TestLoadDefaultsAndTopics(t *testing.T) {
	t.Setenv("SIMMIULATOR_PING_DURATION", "")
	t.Setenv("CONCURRENT_SIMMULATORS", "")
	t.Setenv("SIMMIULATOR_DEVICE_ID", "")
	t.Setenv("MQTT_NAMESPACE", "zeus")
	t.Setenv("MQTT_CONNECTION_TOPIC", "connection")
	t.Setenv("MQTT_TEMPERATURE_TOPIC", "temperature")

	cfg := config.Load()

	if cfg.ConnectionTopic() != "zeus/connection" {
		t.Fatalf("expected zeus/connection, got %q", cfg.ConnectionTopic())
	}
	if cfg.TemperatureTopic() != "zeus/temperature" {
		t.Fatalf("expected zeus/temperature, got %q", cfg.TemperatureTopic())
	}
	if !reflect.DeepEqual(cfg.DeviceIDs(), []string{"sim-1"}) {
		t.Fatalf("expected [sim-1], got %v", cfg.DeviceIDs())
	}
	if cfg.PingDuration <= 0 {
		t.Fatalf("expected positive ping duration, got %v", cfg.PingDuration)
	}
}

func TestLoadConcurrentAndPingOverrides(t *testing.T) {
	t.Setenv("SIMMIULATOR_PING_DURATION", "12")
	t.Setenv("CONCURRENT_SIMMULATORS", "3")
	t.Setenv("SIMMIULATOR_DEVICE_ID", "")

	cfg := config.Load()
	if cfg.PingDuration != 12*time.Second {
		t.Fatalf("expected 12s, got %v", cfg.PingDuration)
	}
	want := []string{"sim-1", "sim-2", "sim-3"}
	if !reflect.DeepEqual(cfg.DeviceIDs(), want) {
		t.Fatalf("expected %v, got %v", want, cfg.DeviceIDs())
	}

	t.Setenv("SIMMIULATOR_PING_DURATION", "0")
	t.Setenv("CONCURRENT_SIMMULATORS", "-1")
	cfg = config.Load()
	if cfg.PingDuration != 5*time.Second || cfg.ConcurrentSimulators != 1 {
		t.Fatalf("expected fallback defaults, got ping=%v concurrent=%d", cfg.PingDuration, cfg.ConcurrentSimulators)
	}

	t.Setenv("CONCURRENT_SIMMULATORS", "12")
	t.Setenv("MQTT_NAMESPACE", "iot-assessment/test-user")
	t.Setenv("GEO_MIN_LAT", "8.0")
	t.Setenv("GEO_MAX_LAT", "37.0")
	t.Setenv("GEO_MIN_LON", "68.0")
	t.Setenv("GEO_MAX_LON", "97.0")
	cfg = config.Load()
	if cfg.ConcurrentSimulators != config.MaxConcurrentSimulators {
		t.Fatalf("expected cap at %d, got %d", config.MaxConcurrentSimulators, cfg.ConcurrentSimulators)
	}
	if cfg.TemperatureTopicFor("sim-1") != "iot-assessment/test-user/devices/sim-1/telemetry" {
		t.Fatalf("unexpected per-device telemetry topic: %q", cfg.TemperatureTopicFor("sim-1"))
	}
	if cfg.GeoBounds.MinLat != 8.0 || cfg.GeoBounds.MaxLat != 37.0 || cfg.GeoBounds.MinLon != 68.0 || cfg.GeoBounds.MaxLon != 97.0 {
		t.Fatalf("unexpected geo bounds: %+v", cfg.GeoBounds)
	}
}
