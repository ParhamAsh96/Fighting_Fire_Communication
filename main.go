package main

import (
    "fighting_fire_communication/grid"
    "fighting_fire_communication/network"
    "os"
    "time"
)

func main() {
    if len(os.Args) > 1 && os.Args[1] == "pump" {
        network.StartPumpServer(":9000")
        return
    }

    if len(os.Args) > 1 && os.Args[1] == "truck" {
        network.StartTruck("localhost:9000")
        return
    }
    sim := grid.NewSimulation(8, 700*time.Millisecond)
    sim.Run(100)
}
