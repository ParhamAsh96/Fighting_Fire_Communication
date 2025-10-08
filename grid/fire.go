package grid

import (
    "math/rand"
)

func (g Grid) StartFireAt(x, y int, intensity int) {
    if x >= 0 && x < GridSize && y >= 0 && y < GridSize {
        g[x][y].FireIntensity = intensity
    }
}

// IgniteRandomFire randomly ignites a fire on an empty cell
func (g Grid) IgniteRandomFires() {
    if rand.Float64() < 0.1 { // 10% chance to start a fire each step
        x := rand.Intn(GridSize)
        y := rand.Intn(GridSize)
        if g[x][y].FireIntensity == 0 {
            g[x][y].FireIntensity = 1
        }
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
