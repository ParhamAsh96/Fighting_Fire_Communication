package main

import (
	"fighting_fire_communication/grid"
	"fighting_fire_communication/network"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "pump" {
		if err := network.StartPumpServer(); err != nil {
			fmt.Println("❌ Pump server error:", err)
		}
		return
	}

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

	// Default mode: Run the local grid simulation (no change here)
	sim := grid.NewSimulation(8, 700*time.Millisecond)
	sim.Run(100)
}
