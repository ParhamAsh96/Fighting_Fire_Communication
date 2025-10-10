package grid

import (
    "fmt"
    "fighting_fire_communication/network"
)

type Firetruck struct {
    ID      int
    X       int
    Y       int
    MsgChan chan string // <-- add this field so the connection can send messages
}

// InitializeTrucks creates a few firetrucks at fixed center position
func InitializeTrucks(num int, g Grid) []Firetruck {
    center := GridSize / 2
    trucks := make([]Firetruck, num)
    for i := 0; i < num; i++ {
        trucks[i] = Firetruck{ID: i + 1, X: center, Y: center}
        trucks[i].StartConnection() // <-- start TCP connection immediately
    }
    g[center][center].HasTruck = true
    return trucks
}

// Firetruck movement logic
func (t *Firetruck) Move(direction string, g Grid) {
    if g[t.X][t.Y].FireIntensity > 0 {
        return // stay and extinguish
    }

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
    }

    g[t.X][t.Y].HasTruck = true
}

// Fire extinguishing + communication
func (t *Firetruck) ExtinguishFire(g Grid, ws *WaterSupply) {
    cell := &g[t.X][t.Y]
    if cell.FireIntensity > 0 {
        waterNeeded := cell.FireIntensity
        waterGiven := ws.RequestWater(waterNeeded)
        cell.FireIntensity -= waterGiven
        if cell.FireIntensity < 0 {
            cell.FireIntensity = 0
        }
        if waterGiven > 0 {
            msg := fmt.Sprintf("Truck %d used %d water at (%d,%d)", t.ID, waterGiven, t.X, t.Y)
            fmt.Println(msg)
            // 🔵 Send a message to the pump
            if t.MsgChan != nil {
                t.MsgChan <- msg
            }
        }
    }
}

// TCP connection setup
func (t *Firetruck) StartConnection() {
    t.MsgChan = make(chan string)
    go func() {
        err := network.StartTruck("localhost:9000", t.MsgChan)
        if err != nil {
            fmt.Println("❌ Truck", t.ID, "connection error:", err)
        }
    }()
}
