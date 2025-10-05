package grid

import (
    "fmt"
    "math/rand"
)

// IgniteRandomFire randomly ignites a fire on an empty cell
func IgniteRandomFire(grid Grid) {
    x := rand.Intn(GridSize)
    y := rand.Intn(GridSize)
    if grid[x][y].FireIntensity == 0 {
        grid[x][y].FireIntensity = 1
        fmt.Printf("Fire ignited at (%d,%d)\n", x, y)
    }
}

// SpreadFires increases intensity of all existing fires
func SpreadFires(grid Grid) {
    for i := 0; i < GridSize; i++ {
        for j := 0; j < GridSize; j++ {
            if grid[i][j].FireIntensity > 0 {
                grid[i][j].FireIntensity++
            }
        }
    }
}
