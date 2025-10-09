package grid

import (
    "fmt"
)
const GridSize = 20

type Cell struct {
    FireIntensity int
    HasTruck      bool
}

type Grid [][]Cell

func InitializeGrid() Grid {
    grid := make(Grid, GridSize)
    for i := 0; i < GridSize; i++ {
        grid[i] = make([]Cell, GridSize)
    }
    return grid
}

func PrintGrid(grid Grid) {
    for i := 0; i < GridSize; i++ {
        for j := 0; j < GridSize; j++ {
            if grid[i][j].HasTruck && grid[i][j].FireIntensity > 0 {
                fmt.Print("🔥 ") // Truck is on fire
            } else if grid[i][j].HasTruck {
                fmt.Print("T ")
            } else if grid[i][j].FireIntensity > 0 {
                fmt.Print("F ")
            } else {
                fmt.Print(". ")
            }
        }
        fmt.Println()
    }
    fmt.Println()
}

// SpreadAndGrowFires increases fire intensity if no truck is nearby.
func (g Grid) SpreadAndGrowFires() {
    for i := 0; i < GridSize; i++ {
        for j := 0; j < GridSize; j++ {
            if g[i][j].FireIntensity > 0 {
                // Check if a truck is nearby (within 1 cell in any direction)
                if !g.isTruckNearby(i, j) {
                    g[i][j].FireIntensity++
                }
            }
        }
    }
}

func (g Grid) isTruckNearby(x, y int) bool {
    for dx := -1; dx <= 1; dx++ {
        for dy := -1; dy <= 1; dy++ {
            nx := x + dx
            ny := y + dy
            if nx >= 0 && nx < GridSize && ny >= 0 && ny < GridSize {
                if g[nx][ny].HasTruck {
                    return true
                }
            }
        }
    }
    return false
}
