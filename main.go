package main

import (
    "fighting_fire_communication/grid"
    "math/rand"
    "time"
)

func main() {
    rand.Seed(time.Now().UnixNano())

    g := grid.InitializeGrid()
    trucks := grid.InitializeTrucks(2, g)

    // Simulation loop
    for t := 0; t < 10; t++ {
        println("Timestep", t)
        grid.IgniteRandomFire(g)
        grid.SpreadFires(g)

        directions := []string{"N", "S", "E", "W"}
        for i := range trucks {
            dir := directions[rand.Intn(len(directions))]
            trucks[i].Move(dir, g)
        }
        grid.PrintGrid(g)
        time.Sleep(1 * time.Second)
    }
}
