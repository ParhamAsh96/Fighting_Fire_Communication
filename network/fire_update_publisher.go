package network

import (
	"fmt"
	"github.com/nats-io/nats.go"
	"encoding/json"
)

// PublishFireUpdates publishes fire location and intensity updates to NATS "fire_updates" channel
func PublishFireUpdates(x, y int, intensity int) error {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        return fmt.Errorf("failed to connect to NATS server: %v", err)
    }
    defer nc.Close()

    fireUpdate := FireUpdate{
        FireID:    fmt.Sprintf("Fire_%d_%d", x, y),
        X:         x,
        Y:         y,
        Intensity: intensity,
    }

    data, err := json.Marshal(fireUpdate)
    if err != nil {
        return fmt.Errorf("failed to marshal fire update: %v", err)
    }

    // Publish to "fire_updates" once
    return nc.Publish("fire_updates", data)
}
