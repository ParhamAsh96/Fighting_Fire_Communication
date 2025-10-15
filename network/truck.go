package network

import (
	"fmt"

	"github.com/nats-io/nats.go"
)

type TruckAction struct {
	TruckID string `json:"truckId"`
	Action  string `json:"action"`
	Payload string `json:"payload"`
	Lamport int    `json:"lamport"`
}

// StartTruck listens for fire updates and sends water requests
func StartTruck(truckID string, msgChan <-chan string) error {
	// Connect to NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close()

	clock := NewLamport()

	// Subscribe to the "fire_updates" channel to receive fire updates
	nc.Subscribe("fire_updates", func(m *nats.Msg) {
		// Print the received fire update
		fmt.Printf("[%s] Received fire update: %s\n", truckID, string(m.Data))

		// Here, you can add logic for the truck to react (e.g., move toward the fire)
		// Example: Move toward the fire location
	})

	// Send water requests to the "water_request" subject (existing functionality)
for raw := range msgChan {
    // Figure out the kind of action from the text.
    action := "STATUS"
    if len(raw) >= 4 && raw[:4] == "MOVE" {
        action = "MOVE"
    } else if len(raw) >= 10 && raw[:10] == "EXTINGUISH" {
        action = "EXTINGUISH"
    }

    // Step 2: If this is an EXTINGUISH action, we need water!
    // So we use the mutual exclusion protocol
    if action == "EXTINGUISH" {
        requestWaterWithMutex(nc, truckID, clock)  // Ask for water (might wait in queue)
        // ... the truck would do extinguishing work here ...
        releaseWater(nc, truckID, clock)           // Tell pump we're done with water
    } else {
        // For other actions (MOVE, STATUS), just send a regular update
        // No need for water, so no mutual exclusion needed
        sendStatusUpdate(nc, truckID, clock, action, raw)
    }
}

    return nil
}