package network

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

// StartTruck sends water requests to the pump via NATS
func StartTruck(truckID string, msgChan <-chan string) error {
	// Connect to the NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close() // Ensure the connection is closed when the function exits

	// Send a water request to the "water_request" subject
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
