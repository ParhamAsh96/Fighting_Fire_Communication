package main

import (
	"fighting_fire_communication/grid"
	"fighting_fire_communication/network"
	"fmt"
	"os"
	"time"
)

func main() {
	// Start pump server if the argument "pump" is passed
	if len(os.Args) > 1 && os.Args[1] == "pump" {
		if err := network.StartPumpServer(); err != nil {
			fmt.Println("❌ Pump server error:", err)
		}
		return
	}

	// Start trucks if the argument "truck" is passed
	if len(os.Args) > 1 && os.Args[1] == "truck" {
		msgChan := make(chan string)

		// Start multiple trucks (8 trucks in this case) in the background
		for i := 1; i <= 8; i++ {
			truckID := fmt.Sprintf("Truck%d", i) // Generate unique truck ID (Truck1, Truck2, ..., Truck8)
			go func(id string) {
				err := network.StartTruck(id, msgChan) // Pass the truck ID and message channel
				if err != nil {
					fmt.Println("❌", id, "error:", err)
				}
			}(truckID)
		}

		// Send some test messages every second to the pump
		for i := 0; ; i++ {
			msgChan <- fmt.Sprintf("Truck status report %d", i+1) // Send status reports from trucks
			time.Sleep(1 * time.Second)
		}
		// Note: Code after the infinite loop is unreachable
	}

	// Default mode: Run the local grid simulation
	go runFireUpdatePublisher() // Run fire updates in a separate goroutine

	sim := grid.NewSimulation(8, 700*time.Millisecond)
	sim.Run(100)
}

// runFireUpdatePublisher simulates fire updates and publishes them to NATS
func runFireUpdatePublisher() {
	// Use the `network` package to publish fire updates
	for {
		err := network.PublishFireUpdates(10, 15, 3) // Example fire update (location, intensity)
		if err != nil {
			fmt.Println("❌ Error sending fire update:", err)
		}
		time.Sleep(5 * time.Second)
	}
}
