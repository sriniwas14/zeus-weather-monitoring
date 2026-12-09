package main

import (
	"context"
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
	"github.com/zeus-monitoring/backend/internal/mqtt"
	"github.com/zeus-monitoring/backend/internal/routes"
	"github.com/zeus-monitoring/backend/internal/utils"
)

func main() {
	logger := utils.NewLogger()
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Warn("timescaledb unavailable at startup", "error", err)
	} else {
		defer pool.Close()
		logger.Info("connected to timescaledb")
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
			logger.Info("mqtt temperature event received", "topic", ev.Topic, "bytes", len(ev.Data))
		default:
			logger.Info("mqtt message received", "topic", ev.Topic, "bytes", len(ev.Data))
		}
	})
	if err != nil {
		logger.Warn("mqtt broker unavailable at startup", "error", err)
	} else {
		defer mqttClient.Close()
		topics := []string{connTopic, tempTopic}
		if subErr := mqtt.SubscribeAll(mqttClient, topics); subErr != nil {
			logger.Warn("mqtt subscribe failed", "topics", topics, "error", subErr)
		} else {
			logger.Info("subscribed to mqtt topics", "topics", topics)
		}
	}

	mux := http.NewServeMux()
	healthCtrl := controllers.NewHealthController(pool)
	routes.Register(mux, healthCtrl)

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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http server shutdown error", "error", err)
	}
}
