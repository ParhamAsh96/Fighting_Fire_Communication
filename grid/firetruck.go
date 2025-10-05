package grid

import "fmt"

type Firetruck struct {
    ID int
    X  int
    Y  int
}

// InitializeTrucks creates a few firetrucks at random or fixed positions
func InitializeTrucks(num int, g Grid) []Firetruck {
    trucks := make([]Firetruck, num)
    for i := 0; i < num; i++ {
        // You can randomize if you prefer
        trucks[i] = Firetruck{ID: i + 1, X: i, Y: 0}
        g[trucks[i].X][trucks[i].Y].HasTruck = true
    }
    return trucks
}

// Move moves a truck in one of four directions: N, S, E, W
func (t *Firetruck) Move(direction string, g Grid) {
    // Clear old position
    g[t.X][t.Y].HasTruck = false

    switch direction {
    case "N":
        if t.X > 0 {
            t.X--
        }
    case "S":
        if t.X < GridSize-1 {
            t.X++
        }
    case "E":
        if t.Y < GridSize-1 {
            t.Y++
        }
    case "W":
        if t.Y > 0 {
            t.Y--
        }
    default:
        fmt.Println("Invalid direction:", direction)
    }

    // Update grid with new position
    g[t.X][t.Y].HasTruck = true
}
