package network

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

// StartTruck listens for fire updates and sends water requests
func StartTruck(truckID string, msgChan <-chan string) error {
	// Connect to NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close()

	// Subscribe to the "fire_updates" channel to receive fire updates
	nc.Subscribe("fire_updates", func(m *nats.Msg) {
		// Print the received fire update
		fmt.Printf("[%s] Received fire update: %s\n", truckID, string(m.Data))

		// Here, you can add logic for the truck to react (e.g., move toward the fire)
		// Example: Move toward the fire location
	})

	// Send water requests to the "water_request" subject (existing functionality)
	for msg := range msgChan {
		response, err := nc.Request("water_request", []byte(msg), 2*time.Second)
		if err != nil {
			log.Printf("[%s] failed to send water request: %v", truckID, err)
			return err
		}

		// Print the response from the pump
		fmt.Printf("[%s] received response: %s\n", truckID, string(response.Data))
	}

	return nil
}
