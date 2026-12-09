package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const MaxConcurrentSimulators = 5

// GeoBounds defines the latitude/longitude bounding box for simulated devices.
type GeoBounds struct {
	MinLat float64
	MaxLat float64
	MinLon float64
	MaxLon float64
}

// Config holds runtime configuration for the simulator runner.
type Config struct {
	MQTTBroker           string
	MQTTNamespace        string
	MQTTConnectionTopic  string
	MQTTTemperatureTopic string
	MQTTOrderTopic       string
	DeviceID             string
	DeviceType           string
	PingDuration         time.Duration
	ConcurrentSimulators int
	GeoBounds            GeoBounds
}

// Load reads .env (if present) and environment variables with defaults.
func Load() Config {
	loadDotEnvIfPresent(".env", "../.env")

	pingSeconds := getEnvInt("SIMMIULATOR_PING_DURATION", 5)
	concurrent := getEnvInt("CONCURRENT_SIMMULATORS", 1)
	if concurrent > MaxConcurrentSimulators {
		concurrent = MaxConcurrentSimulators
	}

	minLat := getEnvFloat("GEO_MIN_LAT", -60.0)
	maxLat := getEnvFloat("GEO_MAX_LAT", 70.0)
	if minLat > maxLat {
		minLat, maxLat = maxLat, minLat
	}
	minLon := getEnvFloat("GEO_MIN_LON", -180.0)
	maxLon := getEnvFloat("GEO_MAX_LON", 180.0)
	if minLon > maxLon {
		minLon, maxLon = maxLon, minLon
	}

	return Config{
		MQTTBroker:           getEnv("MQTT_BROKER", "tcp://127.0.0.1:1883"),
		MQTTNamespace:        getEnv("MQTT_NAMESPACE", "zeus"),
		MQTTConnectionTopic:  getEnv("MQTT_CONNECTION_TOPIC", "connection"),
		MQTTTemperatureTopic: getEnv("MQTT_TEMPERATURE_TOPIC", "temperature"),
		MQTTOrderTopic:       getEnv("MQTT_ORDER_TOPIC", "order"),
		DeviceID:             getEnv("SIMMIULATOR_DEVICE_ID", ""),
		DeviceType:           getEnv("SIMMIULATOR_DEVICE_TYPE", "temperature-humidity-simulator"),
		PingDuration:         time.Duration(pingSeconds) * time.Second,
		ConcurrentSimulators: concurrent,
		GeoBounds: GeoBounds{
			MinLat: minLat,
			MaxLat: maxLat,
			MinLon: minLon,
			MaxLon: maxLon,
		},
	}
}

// DeviceIDs returns deterministic, persistent device IDs (sim-1 .. sim-N).
// If SIMMIULATOR_DEVICE_ID is explicitly set and ConcurrentSimulators == 1, it is used.
func (c Config) DeviceIDs() []string {
	if c.ConcurrentSimulators <= 1 && c.DeviceID != "" {
		return []string{c.DeviceID}
	}
	ids := make([]string, c.ConcurrentSimulators)
	for i := 0; i < c.ConcurrentSimulators; i++ {
		ids[i] = fmt.Sprintf("sim-%d", i+1)
	}
	return ids
}

// ConnectionTopic returns the full MQTT connection/registration topic.
func (c Config) ConnectionTopic() string {
	return BuildTopic(c.MQTTNamespace, c.MQTTConnectionTopic)
}

// TemperatureTopic returns the full MQTT temperature telemetry topic.
func (c Config) TemperatureTopic() string {
	return BuildTopic(c.MQTTNamespace, c.MQTTTemperatureTopic)
}

// ConnectionTopicFor returns the namespaced per-device connection topic.
func (c Config) ConnectionTopicFor(deviceID string) string {
	return BuildTopic(c.MQTTNamespace, "devices/"+strings.Trim(deviceID, "/")+"/connection")
}

// TemperatureTopicFor returns the namespaced per-device telemetry topic.
func (c Config) TemperatureTopicFor(deviceID string) string {
	return BuildTopic(c.MQTTNamespace, "devices/"+strings.Trim(deviceID, "/")+"/telemetry")
}

// OrderTopic returns the full MQTT order/command topic.
func (c Config) OrderTopic() string {
	return BuildTopic(c.MQTTNamespace, c.MQTTOrderTopic)
}

func getEnvFloat(key string, fallback float64) float64 {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return fallback
	}
	return parsed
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
