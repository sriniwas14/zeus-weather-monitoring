package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/zeus-monitoring/simmulator/internal/config"
	"github.com/zeus-monitoring/simmulator/internal/sim"
)

type locationPayload struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type registrationPayload struct {
	DeviceID   string          `json:"device_id"`
	DeviceType string          `json:"device_type"`
	Event      string          `json:"event"`
	Timestamp  time.Time       `json:"timestamp"`
	Location   locationPayload `json:"location"`
}

type temperaturePayload struct {
	DeviceID     string          `json:"device_id"`
	Timestamp    time.Time       `json:"timestamp"`
	SequenceNo   int64           `json:"sequence_no"`
	TemperatureC float64         `json:"temperature_c"`
	HumidityPct  float64         `json:"humidity_pct"`
	Location     locationPayload `json:"location"`
}

type orderPayload struct {
	DeviceID string `json:"device_id"`
	Command  string `json:"command"`
	Enabled  *bool  `json:"enabled"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()
	deviceIDs := cfg.DeviceIDs()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("starting simulator pool",
		"count", len(deviceIDs),
		"devices", deviceIDs,
		"ping_duration", cfg.PingDuration.String(),
	)

	var wg sync.WaitGroup
	enabledByDevice := make(map[string]*atomic.Bool, len(deviceIDs))
	for _, deviceID := range deviceIDs {
		flag := &atomic.Bool{}
		flag.Store(true)
		enabledByDevice[deviceID] = flag
	}

	orderTopic := cfg.OrderTopic()
	opts := mqtt.NewClientOptions().
		AddBroker(cfg.MQTTBroker).
		SetClientID("zeus-simulator").
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetKeepAlive(30 * time.Second).
		SetOnConnectHandler(func(c mqtt.Client) {
			tok := c.Subscribe(orderTopic, 1, func(_ mqtt.Client, msg mqtt.Message) {
				var order orderPayload
				if err := json.Unmarshal(msg.Payload(), &order); err != nil {
					return
				}
				enabled, ok := enabledByDevice[order.DeviceID]
				if !ok {
					return
				}
				next := enabled.Load()
				if order.Enabled != nil {
					next = *order.Enabled
				} else if order.Command == "turn_on" {
					next = true
				} else if order.Command == "turn_off" {
					next = false
				}
				enabled.Store(next)
				logger.Info("device order applied", "device_id", order.DeviceID, "enabled", next)
			})
			if !waitTokenWithContext(ctx, tok) {
				return
			}
			if err := tok.Error(); err != nil {
				logger.Warn("failed to subscribe to order topic", "topic", orderTopic, "error", err)
			}
		})

	client := mqtt.NewClient(opts)
	if err := connectWithContext(ctx, client); err != nil {
		if ctx.Err() == nil {
			logger.Error("failed to connect to mqtt broker", "broker", cfg.MQTTBroker, "error", err)
		}
		return
	}
	defer client.Disconnect(250)

	for _, deviceID := range deviceIDs {
		wg.Add(1)
		go runDevice(ctx, logger, cfg, client, deviceID, enabledByDevice[deviceID], &wg)
	}

	wg.Wait()
	logger.Info("all simulators stopped")
}

func runDevice(ctx context.Context, logger *slog.Logger, cfg config.Config, client mqtt.Client, deviceID string, enabled *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()

	state := sim.NewDeterministicSensorStateInBounds(deviceID, sim.GeoBounds{
		MinLat: cfg.GeoBounds.MinLat,
		MaxLat: cfg.GeoBounds.MaxLat,
		MinLon: cfg.GeoBounds.MinLon,
		MaxLon: cfg.GeoBounds.MaxLon,
	})

	logger.Info("simulator connected",
		"device_id", deviceID,
		"broker", cfg.MQTTBroker,
		"ping_duration", cfg.PingDuration.String(),
		"latitude", round4(state.Latitude),
		"longitude", round4(state.Longitude),
		"initial_temp_c", round2(state.Temperature.Value),
		"initial_humidity_pct", round2(state.Humidity.Value),
	)

	if err := registerDevice(ctx, client, cfg, deviceID, state); err != nil {
		if ctx.Err() == nil {
			logger.Error("failed to register device", "device_id", deviceID, "topic", cfg.ConnectionTopicFor(deviceID), "error", err)
		}
		return
	}
	logger.Info("device registered", "device_id", deviceID, "topic", cfg.ConnectionTopicFor(deviceID))

	pingSeconds := cfg.PingDuration.Seconds()
	pingTicker := time.NewTicker(cfg.PingDuration)
	defer pingTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("shutting down simulator", "device_id", deviceID)
			return
		case <-pingTicker.C:
			if !enabled.Load() {
				continue
			}
			state.TickBy(pingSeconds)
			if err := publishReading(client, cfg, deviceID, state); err != nil {
				logger.Warn("failed to publish temperature reading", "device_id", deviceID, "topic", cfg.TemperatureTopicFor(deviceID), "error", err)
				continue
			}
			logger.Info("published reading",
				"device_id", deviceID,
				"sequence_no", state.SequenceNo,
				"temperature_c", round2(state.Temperature.Value),
				"humidity_pct", round2(state.Humidity.Value),
			)
		}
	}
}

func connectWithContext(ctx context.Context, client mqtt.Client) error {
	tok := client.Connect()
	if !waitTokenWithContext(ctx, tok) {
		return ctx.Err()
	}
	return tok.Error()
}

func waitTokenWithContext(ctx context.Context, tok mqtt.Token) bool {
	for !tok.WaitTimeout(250 * time.Millisecond) {
		if ctx.Err() != nil {
			return false
		}
	}
	return true
}

func registerDevice(ctx context.Context, client mqtt.Client, cfg config.Config, deviceID string, state *sim.SensorState) error {
	payload := registrationPayload{
		DeviceID:   deviceID,
		DeviceType: cfg.DeviceType,
		Event:      "register",
		Timestamp:  time.Now().UTC(),
		Location: locationPayload{
			Latitude:  round4(state.Latitude),
			Longitude: round4(state.Longitude),
		},
	}
	return publishJSON(ctx, client, cfg.ConnectionTopicFor(deviceID), payload)
}

func publishReading(client mqtt.Client, cfg config.Config, deviceID string, state *sim.SensorState) error {
	payload := temperaturePayload{
		DeviceID:     deviceID,
		Timestamp:    time.Now().UTC(),
		SequenceNo:   state.NextSequence(),
		TemperatureC: round2(state.Temperature.Value),
		HumidityPct:  round2(state.Humidity.Value),
		Location: locationPayload{
			Latitude:  round4(state.Latitude),
			Longitude: round4(state.Longitude),
		},
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	// Fire-and-forget QoS 1 publish so broker latency does not stall the tick loop.
	client.Publish(cfg.TemperatureTopicFor(deviceID), 1, false, data)
	return nil
}

func publishJSON(ctx context.Context, client mqtt.Client, topic string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	tok := client.Publish(topic, 1, false, data)
	if !waitTokenWithContext(ctx, tok) {
		return ctx.Err()
	}
	return tok.Error()
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
