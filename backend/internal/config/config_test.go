package config_test

import (
	"testing"
	"time"

	"github.com/zeus-monitoring/backend/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("MQTT_NAMESPACE", "")
	t.Setenv("MQTT_CONNECTION_TOPIC", "")
	t.Setenv("MQTT_TEMPERATURE_TOPIC", "")

	cfg := config.Load()

	if got := cfg.ConnectionTopic(); got != "zeus/connection" {
		t.Fatalf("expected zeus/connection, got %q", got)
	}
	if got := cfg.TemperatureTopic(); got != "zeus/temperature" {
		t.Fatalf("expected zeus/temperature, got %q", got)
	}
}

func TestLoadCustomNamespaceAndTopics(t *testing.T) {
	t.Setenv("MQTT_NAMESPACE", "/plant-1/")
	t.Setenv("MQTT_CONNECTION_TOPIC", "/devices/connection")
	t.Setenv("MQTT_TEMPERATURE_TOPIC", "sensors/temperature/")

	cfg := config.Load()

	if got := cfg.ConnectionTopic(); got != "plant-1/devices/connection" {
		t.Fatalf("expected plant-1/devices/connection, got %q", got)
	}
	if got := cfg.TemperatureTopic(); got != "plant-1/sensors/temperature" {
		t.Fatalf("expected plant-1/sensors/temperature, got %q", got)
	}
	if got := cfg.WildcardTemperatureTopic(); got != "plant-1/devices/+/telemetry" {
		t.Fatalf("expected plant-1/devices/+/telemetry, got %q", got)
	}
	if got := cfg.WildcardConnectionTopic(); got != "plant-1/devices/+/connection" {
		t.Fatalf("expected plant-1/devices/+/connection, got %q", got)
	}
}

func TestBuildTopicEmptyNamespace(t *testing.T) {
	if got := config.BuildTopic("", "/connection/"); got != "connection" {
		t.Fatalf("expected connection, got %q", got)
	}
}

func TestLoadIngestDefaultsAndOverrides(t *testing.T) {
	t.Setenv("INGEST_WORKERS", "")
	t.Setenv("INGEST_QUEUE_SIZE", "")
	t.Setenv("INGEST_BATCH_SIZE", "")
	t.Setenv("INGEST_FLUSH_INTERVAL", "")

	cfg := config.Load()
	if cfg.IngestWorkers != 4 || cfg.IngestQueueSize != 4096 || cfg.IngestBatchSize != 500 || cfg.IngestFlushInterval != 200*time.Millisecond {
		t.Fatalf("unexpected ingest defaults: %+v", cfg)
	}

	t.Setenv("INGEST_WORKERS", "8")
	t.Setenv("INGEST_QUEUE_SIZE", "8192")
	t.Setenv("INGEST_BATCH_SIZE", "250")
	t.Setenv("INGEST_FLUSH_INTERVAL", "500ms")

	cfg = config.Load()
	if cfg.IngestWorkers != 8 || cfg.IngestQueueSize != 8192 || cfg.IngestBatchSize != 250 || cfg.IngestFlushInterval != 500*time.Millisecond {
		t.Fatalf("unexpected ingest overrides: %+v", cfg)
	}

	// Non-positive or invalid values should fall back to defaults.
	t.Setenv("INGEST_WORKERS", "0")
	t.Setenv("INGEST_FLUSH_INTERVAL", "invalid")

	cfg = config.Load()
	if cfg.IngestWorkers != 4 || cfg.IngestFlushInterval != 200*time.Millisecond {
		t.Fatalf("expected fallback to defaults on invalid values, got %+v", cfg)
	}
}
