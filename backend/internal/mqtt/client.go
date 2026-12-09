package mqtt

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mutablelogic/go-mosquitto/pkg/mosquitto"
)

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
