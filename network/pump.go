package network

import (
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
)

// StartPumpServer starts a NATS server and listens for water requests
func StartPumpServer() error {
	// Connect to the NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close() // Ensure the connection is closed when the function exits

	// Subscribe to the "water_request" subject (channel)
	_, err = nc.Subscribe("water_request", func(m *nats.Msg) {
		// Handle the incoming message from the truck
		fmt.Printf("💧 Received request: %s\n", string(m.Data))

		// Respond with an acknowledgment
		response := fmt.Sprintf("💧 Pump ack: %s", m.Data)
		m.Respond([]byte(response)) // Send response back to the truck
	})

	// Check if there is an error with the subscription
	if err != nil {
		log.Fatal(err)
	}

	// Block the function to keep the server running and listening for messages indefinitely
	select {}
}
