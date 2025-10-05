package grid

import "fmt"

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
            if grid[i][j].HasTruck {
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
