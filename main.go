package main

import (
    "fighting_fire_communication/grid"
    "time"
)

func main() {
    sim := grid.NewSimulation(8, 700*time.Millisecond)
    sim.Run(100)
}
