package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration for a simulator instance.
type Config struct {
	MQTTBroker           string
	MQTTNamespace        string
	MQTTConnectionTopic  string
	MQTTTemperatureTopic string
	DeviceID             string
	DeviceType           string
	PingDuration         time.Duration
}

// Load reads .env (if present) and environment variables with defaults.
func Load() Config {
	loadDotEnvIfPresent(".env", "../.env")

	deviceID := getEnv("SIMMIULATOR_DEVICE_ID", "")
	if deviceID == "" {
		deviceID = randomDeviceID()
	}

	pingSeconds := getEnvInt("SIMMIULATOR_PING_DURATION", 5)

	return Config{
		MQTTBroker:           getEnv("MQTT_BROKER", "tcp://127.0.0.1:1883"),
		MQTTNamespace:        getEnv("MQTT_NAMESPACE", "zeus"),
		MQTTConnectionTopic:  getEnv("MQTT_CONNECTION_TOPIC", "connection"),
		MQTTTemperatureTopic: getEnv("MQTT_TEMPERATURE_TOPIC", "temperature"),
		DeviceID:             deviceID,
		DeviceType:           getEnv("SIMMIULATOR_DEVICE_TYPE", "temperature-humidity-simulator"),
		PingDuration:         time.Duration(pingSeconds) * time.Second,
	}
}

// ConnectionTopic returns the full MQTT connection/registration topic.
func (c Config) ConnectionTopic() string {
	return BuildTopic(c.MQTTNamespace, c.MQTTConnectionTopic)
}

// TemperatureTopic returns the full MQTT temperature telemetry topic.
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

func randomDeviceID() string {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "sim-default"
	}
	return "sim-" + hex.EncodeToString(buf)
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

func loadDotEnvIfPresent(paths ...string) {
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			if k != "" && os.Getenv(k) == "" {
				_ = os.Setenv(k, v)
			}
		}
		_ = f.Close()
		return
	}
}
