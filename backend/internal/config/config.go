package config

import (
	"os"
	"strings"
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
