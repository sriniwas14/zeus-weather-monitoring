package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mutablelogic/go-mosquitto/pkg/mosquitto"
	"github.com/zeus-monitoring/backend/internal/config"
	"github.com/zeus-monitoring/backend/internal/controllers"
	"github.com/zeus-monitoring/backend/internal/db"
	"github.com/zeus-monitoring/backend/internal/ingestor"
	"github.com/zeus-monitoring/backend/internal/live"
	"github.com/zeus-monitoring/backend/internal/mqtt"
	"github.com/zeus-monitoring/backend/internal/routes"
	"github.com/zeus-monitoring/backend/internal/utils"
)

func main() {
	logger := utils.NewLogger()
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	liveHub := live.NewHub()
	var queryStore db.QueryStore
	var tempIngestor *ingestor.TemperatureIngestor
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Warn("timescaledb unavailable at startup", "error", err)
	} else {
		defer pool.Close()
		logger.Info("connected to timescaledb")

		if schemaErr := db.EnsureSchema(ctx, pool); schemaErr != nil {
			logger.Error("failed to ensure database schema", "error", schemaErr)
		} else {
			logger.Info("database schema ready")
		}

		store := db.NewTimescaleStore(pool)
		queryStore = store
		tempIngestor = ingestor.NewTemperatureIngestor(store, logger, ingestor.Options{
			Workers:       cfg.IngestWorkers,
			QueueSize:     cfg.IngestQueueSize,
			BatchSize:     cfg.IngestBatchSize,
			FlushInterval: cfg.IngestFlushInterval,
			LivePublisher: liveHub,
		})
		tempIngestor.Start()
		logger.Info("temperature ingestor started",
			"workers", cfg.IngestWorkers,
			"queue_size", cfg.IngestQueueSize,
			"batch_size", cfg.IngestBatchSize,
			"flush_interval", cfg.IngestFlushInterval,
		)
	}

	connTopic := cfg.ConnectionTopic()
	tempTopic := cfg.TemperatureTopic()

	mqttClient, err := mqtt.Connect(ctx, cfg.MQTTBroker, cfg.MQTTClient, func(ev *mosquitto.Event) {
		if ev.Err != nil {
			logger.Error("mqtt event error", "error", ev.Err)
			return
		}
		if ev.Topic == "" {
			return
		}

		switch ev.Topic {
		case connTopic:
			logger.Info("mqtt connection event received", "topic", ev.Topic, "bytes", len(ev.Data))
		case tempTopic:
			if tempIngestor == nil {
				logger.Warn("temperature message dropped: database unavailable", "topic", ev.Topic)
				return
			}
			tempIngestor.Enqueue(ev.Data)
		default:
			logger.Info("mqtt message received", "topic", ev.Topic, "bytes", len(ev.Data))
		}
	})
	if err != nil {
		logger.Warn("mqtt broker unavailable at startup", "error", err)
	} else {
		topics := []string{connTopic, tempTopic}
		if subErr := mqtt.SubscribeAll(mqttClient, topics); subErr != nil {
			logger.Warn("mqtt subscribe failed", "topics", topics, "error", subErr)
		} else {
			logger.Info("subscribed to mqtt topics", "topics", topics)
		}
	}

	mux := http.NewServeMux()
	healthCtrl := controllers.NewHealthController(pool)
	var orderPub controllers.CommandPublisher
	if mqttClient != nil {
		orderPub = &mqttOrderPublisher{
			client: mqttClient,
			topic:  cfg.OrderTopic(),
		}
	}
	devicesCtrl := controllers.NewDevicesController(queryStore, orderPub)
	liveCtrl := controllers.NewLiveController(liveHub)
	routes.Register(mux, healthCtrl, devicesCtrl, liveCtrl)

	srv := &http.Server{
		Addr:              cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("http server listening", "addr", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down backend")

	if mqttClient != nil {
		if err := mqttClient.Close(); err != nil {
			logger.Error("mqtt client close error", "error", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if tempIngestor != nil {
		if err := tempIngestor.Stop(shutdownCtx); err != nil {
			logger.Error("temperature ingestor shutdown error", "error", err)
		} else {
			stats := tempIngestor.Stats()
			logger.Info("temperature ingestor stopped",
				"received", stats.Received,
				"ingested", stats.Ingested,
				"dropped", stats.Dropped,
				"parse_errors", stats.ParseErrors,
				"db_errors", stats.DBErrors,
			)
		}
	}

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown error", "error", err)
	}
}

type mqttOrderPublisher struct {
	client *mosquitto.Client
	topic  string
}

func (p *mqttOrderPublisher) PublishOrder(deviceID string, enabled bool) error {
	cmd := "turn_off"
	if enabled {
		cmd = "turn_on"
	}
	payload, err := json.Marshal(map[string]any{
		"device_id": deviceID,
		"command":   cmd,
		"enabled":   enabled,
		"timestamp": time.Now().UTC(),
	})
	if err != nil {
		return err
	}
	return mqtt.Publish(p.client, p.topic, payload)
}
