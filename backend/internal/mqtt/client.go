package mqtt

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	mosqconst "github.com/mutablelogic/go-mosquitto"
	"github.com/mutablelogic/go-mosquitto/pkg/mosquitto"
)

// ManagedClient wraps go-mosquitto with automatic reconnect and topic resubscription.
type ManagedClient struct {
	broker   string
	clientID string
	topics   []string
	handler  mosquitto.EventFunc
	logger   *slog.Logger

	mu     sync.RWMutex
	client *mosquitto.Client
	closed bool

	reconnectCh chan struct{}
	doneCh      chan struct{}
}

// StartManaged connects to the MQTT broker and maintains the connection with automatic
// reconnection and resubscription until ctx is canceled or Close is called.
func StartManaged(
	ctx context.Context,
	broker, clientID string,
	topics []string,
	handler mosquitto.EventFunc,
	logger *slog.Logger,
) *ManagedClient {
	if logger == nil {
		logger = slog.Default()
	}
	mc := &ManagedClient{
		broker:      broker,
		clientID:    clientID,
		topics:      append([]string(nil), topics...),
		handler:     handler,
		logger:      logger,
		reconnectCh: make(chan struct{}, 1),
		doneCh:      make(chan struct{}),
	}

	// Attempt an immediate initial connection synchronously so startup logs/publishers
	// have a connected client right away when the broker is already up.
	if err := mc.connectAndSubscribe(ctx); err != nil {
		logger.Warn("mqtt broker unavailable at startup, will retry in background", "broker", broker, "error", err)
		mc.triggerReconnect()
	}

	go mc.loop(ctx)
	return mc
}

func (m *ManagedClient) triggerReconnect() {
	select {
	case m.reconnectCh <- struct{}{}:
	default:
	}
}

func (m *ManagedClient) loop(ctx context.Context) {
	defer close(m.doneCh)

	const retryInterval = 2 * time.Second
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.reconnectCh:
		}

		for {
			if ctx.Err() != nil {
				return
			}
			m.mu.RLock()
			closed := m.closed
			alreadyConnected := m.client != nil
			m.mu.RUnlock()
			if closed || alreadyConnected {
				break
			}

			if err := m.connectAndSubscribe(ctx); err != nil {
				m.logger.Warn("mqtt reconnect failed, retrying", "broker", m.broker, "error", err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(retryInterval):
					continue
				}
			}
			m.logger.Info("mqtt reconnected and resubscribed", "broker", m.broker, "topics", m.topics)
			break
		}
	}
}

func (m *ManagedClient) connectAndSubscribe(ctx context.Context) error {
	m.mu.RLock()
	if m.closed {
		m.mu.RUnlock()
		return errors.New("mqtt client closed")
	}
	m.mu.RUnlock()

	client, err := Connect(ctx, m.broker, m.clientID, func(ev *mosquitto.Event) {
		if ev.Type == mosqconst.MOSQ_FLAG_EVENT_DISCONNECT {
			m.logger.Warn("mqtt disconnected, scheduling reconnect", "error", ev.Err)
			m.dropClient()
			m.triggerReconnect()
			return
		}
		if m.handler != nil {
			m.handler(ev)
		}
	})
	if err != nil {
		return err
	}

	if err := SubscribeAll(client, m.topics); err != nil {
		_ = client.Close()
		return err
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		_ = client.Close()
		return errors.New("mqtt client closed")
	}
	old := m.client
	m.client = client
	m.mu.Unlock()

	if old != nil {
		_ = old.Close()
	}
	return nil
}

func (m *ManagedClient) dropClient() {
	m.mu.Lock()
	old := m.client
	m.client = nil
	m.mu.Unlock()

	if old != nil {
		// Close asynchronously to avoid deadlocking if called from inside mosquitto's loop callback.
		go func() { _ = old.Close() }()
	}
}

// Publish sends data to topic with QoS 1 using the active connection.
func (m *ManagedClient) Publish(topic string, data []byte) error {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return errors.New("mqtt client not connected")
	}
	return Publish(client, topic, data)
}

// Close shuts down the managed MQTT client and waits for the reconnect loop to exit.
func (m *ManagedClient) Close() error {
	m.mu.Lock()
	m.closed = true
	client := m.client
	m.client = nil
	m.mu.Unlock()

	var err error
	if client != nil {
		err = client.Close()
	}
	<-m.doneCh
	return err
}

// Connect initializes a go-mosquitto client with the provided broker and client ID.
func Connect(ctx context.Context, broker, clientID string, handler mosquitto.EventFunc) (*mosquitto.Client, error) {
	host := strings.TrimPrefix(broker, "tcp://")
	host = strings.TrimPrefix(host, "mqtt://")
	cfg := mosquitto.NewConfigWithBroker(host).
		WithClientId(clientID).
		WithKeepalive(30 * time.Second).
		WithCallback(handler)

	client, err := mosquitto.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect mosquitto client: %w", err)
	}

	return client, nil
}

// SubscribeAll subscribes to each topic in topics with QoS 1.
func SubscribeAll(client *mosquitto.Client, topics []string) error {
	for _, topic := range topics {
		if _, err := client.Subscribe(topic, mosquitto.OptAtLeastOnce()); err != nil {
			return fmt.Errorf("subscribe %q: %w", topic, err)
		}
	}
	return nil
}

// Publish sends data to topic with QoS 1.
func Publish(client *mosquitto.Client, topic string, data []byte) error {
	if _, err := client.Publish(topic, data, mosquitto.OptAtLeastOnce()); err != nil {
		return fmt.Errorf("publish %q: %w", topic, err)
	}
	return nil
}
