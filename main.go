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
        network.StartPumpServer(":9000")
        return
    }

    if len(os.Args) > 1 && os.Args[1] == "truck" {
        msgChan := make(chan string)

        // Start truck in background
        go func() {
            err := network.StartTruck("localhost:9000", msgChan)
            if err != nil {
                fmt.Println("❌ Truck error:", err)
            }
        }()

        // Send some test messages every second
        for i := 0; i < 5; i++ {
            msgChan <- fmt.Sprintf("Truck status report %d", i+1)
            time.Sleep(1 * time.Second)
        }

        // Close channel after done
        close(msgChan)
        return
    }

    // Default mode: Run local grid simulation
    sim := grid.NewSimulation(8, 700*time.Millisecond)
    sim.Run(100)
}