package network

import (
	"fmt"
	"log" // Import the "log" package

	"github.com/nats-io/nats.go"
)

// PublishFireUpdates publishes fire location and intensity updates to NATS "fire_updates" channel
func PublishFireUpdates(x, y int, intensity int) error {
	// Connect to NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		log.Fatal("Failed to connect to NATS server:", err) // Using log.Fatal to output the error and exit
		return err
	}
	defer nc.Close()

	// Construct the fire update message
	fireUpdate := fmt.Sprintf("Fire at location (%d, %d) with intensity: %d", x, y, intensity)
	fmt.Println("Publishing fire update:", fireUpdate)

	// Publish the fire update message to the "fire_updates" channel
	err = nc.Publish("fire_updates", []byte(fireUpdate))
	if err != nil {
		log.Fatal("Failed to publish fire update to NATS:", err) // Using log.Fatal here as well
		return err
	}

	return nil
}
