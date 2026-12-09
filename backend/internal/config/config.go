package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration for the backend service.
type Config struct {
	Port                 string
	DatabaseURL          string
	MQTTBroker           string
	MQTTClient           string
	MQTTNamespace        string
	MQTTConnectionTopic  string
	MQTTTemperatureTopic string
	MQTTOrderTopic       string
	IngestWorkers        int
	IngestQueueSize      int
	IngestBatchSize      int
	IngestFlushInterval  time.Duration
}

// Load reads configuration from environment variables with local defaults.
func Load() Config {
	return Config{
		Port:                 getEnv("PORT", ":8080"),
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/zeus?sslmode=disable"),
		MQTTBroker:           getEnv("MQTT_BROKER", "tcp://127.0.0.1:1883"),
		MQTTClient:           getEnv("MQTT_CLIENT_ID", "zeus-backend"),
		MQTTNamespace:        getEnv("MQTT_NAMESPACE", "zeus"),
		MQTTConnectionTopic:  getEnv("MQTT_CONNECTION_TOPIC", "connection"),
		MQTTTemperatureTopic: getEnv("MQTT_TEMPERATURE_TOPIC", "temperature"),
		MQTTOrderTopic:       getEnv("MQTT_ORDER_TOPIC", "order"),
		IngestWorkers:        getEnvInt("INGEST_WORKERS", 4),
		IngestQueueSize:      getEnvInt("INGEST_QUEUE_SIZE", 4096),
		IngestBatchSize:      getEnvInt("INGEST_BATCH_SIZE", 500),
		IngestFlushInterval:  getEnvDuration("INGEST_FLUSH_INTERVAL", 200*time.Millisecond),
	}
}

// ConnectionTopic returns the full MQTT connection topic under MQTTNamespace.
func (c Config) ConnectionTopic() string {
	return BuildTopic(c.MQTTNamespace, c.MQTTConnectionTopic)
}

// TemperatureTopic returns the full MQTT temperature topic under MQTTNamespace.
func (c Config) TemperatureTopic() string {
	return BuildTopic(c.MQTTNamespace, c.MQTTTemperatureTopic)
}

// OrderTopic returns the full MQTT order/command topic under MQTTNamespace.
func (c Config) OrderTopic() string {
	return BuildTopic(c.MQTTNamespace, c.MQTTOrderTopic)
}

// WildcardConnectionTopic returns the namespaced wildcard topic for device connection events.
func (c Config) WildcardConnectionTopic() string {
	return BuildTopic(c.MQTTNamespace, "devices/+/connection")
}

// WildcardTemperatureTopic returns the namespaced wildcard topic for device telemetry events.
func (c Config) WildcardTemperatureTopic() string {
	return BuildTopic(c.MQTTNamespace, "devices/+/telemetry")
}

// BuildTopic joins an optional namespace and topic path with normalized slashes.
func BuildTopic(namespace, topic string) string {
	ns := strings.Trim(namespace, "/")
	t := strings.Trim(topic, "/")
	if ns == "" {
		return t
	}
	if t == "" {
		return ns
	}
	return ns + "/" + t
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(val)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(val)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
