package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/zeus-monitoring/simmulator/internal/config"
)

func TestLoadDefaultsAndTopics(t *testing.T) {
	t.Setenv("SIMMIULATOR_PING_DURATION", "")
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
	if !strings.HasPrefix(cfg.DeviceID, "sim-") {
		t.Fatalf("expected generated sim- prefix device id, got %q", cfg.DeviceID)
	}
	if cfg.PingDuration <= 0 {
		t.Fatalf("expected positive ping duration, got %v", cfg.PingDuration)
	}
}

func TestLoadPingDurationOverrideAndFallback(t *testing.T) {
	t.Setenv("SIMMIULATOR_PING_DURATION", "12")
	t.Setenv("SIMMIULATOR_DEVICE_ID", "sensor-custom-01")

	cfg := config.Load()
	if cfg.PingDuration != 12*time.Second {
		t.Fatalf("expected 12s, got %v", cfg.PingDuration)
	}
	if cfg.DeviceID != "sensor-custom-01" {
		t.Fatalf("expected sensor-custom-01, got %q", cfg.DeviceID)
	}

	t.Setenv("SIMMIULATOR_PING_DURATION", "0")
	cfg = config.Load()
	if cfg.PingDuration != 5*time.Second {
		t.Fatalf("expected 5s fallback on 0, got %v", cfg.PingDuration)
	}
}
