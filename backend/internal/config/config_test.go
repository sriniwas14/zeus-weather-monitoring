package config_test

import (
	"testing"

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
}

func TestBuildTopicEmptyNamespace(t *testing.T) {
	if got := config.BuildTopic("", "/connection/"); got != "connection" {
		t.Fatalf("expected connection, got %q", got)
	}
}
