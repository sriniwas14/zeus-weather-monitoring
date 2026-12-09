package config

import "os"

// Config holds runtime configuration for the backend service.
type Config struct {
	Port        string
	DatabaseURL string
	MQTTBroker  string
	MQTTClient  string
	MQTTTopic   string
}

// Load reads configuration from environment variables with local defaults.
func Load() Config {
	return Config{
		Port:        getEnv("PORT", ":8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/zeus?sslmode=disable"),
		MQTTBroker:  getEnv("MQTT_BROKER", "tcp://127.0.0.1:1883"),
		MQTTClient:  getEnv("MQTT_CLIENT_ID", "zeus-backend"),
		MQTTTopic:   getEnv("MQTT_TOPIC", "sensors/#"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
