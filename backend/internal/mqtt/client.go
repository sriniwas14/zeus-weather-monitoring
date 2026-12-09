package mqtt

import (
	"context"
	"fmt"
	"time"

	"github.com/mutablelogic/go-mosquitto/pkg/mosquitto"
)

// Connect initializes a go-mosquitto client with the provided broker and client ID.
func Connect(ctx context.Context, broker, clientID string, handler mosquitto.EventFunc) (*mosquitto.Client, error) {
	cfg := mosquitto.NewConfigWithBroker(broker).
		WithClientId(clientID).
		WithKeepalive(30 * time.Second).
		WithCallback(handler)

	client, err := mosquitto.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect mosquitto client: %w", err)
	}

	return client, nil
}
