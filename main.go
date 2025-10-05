package main

import (
    "fighting_fire_communication/grid"
    "math/rand"
    "time"
)

func main() {
    rand.Seed(time.Now().UnixNano())

    g := grid.InitializeGrid()

    // Simulation loop
    for t := 0; t < 10; t++ {
        println("Timestep", t)
        grid.IgniteRandomFire(g)
        grid.SpreadFires(g)
        grid.PrintGrid(g)
        time.Sleep(1 * time.Second)
    }
}
