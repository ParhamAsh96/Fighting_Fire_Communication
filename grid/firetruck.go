package grid

import (
	"fighting_fire_communication/network"
	"fmt"
	"math"
	"math/rand"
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
		truckID := fmt.Sprintf("Truck%d", i+1) // Generate unique NATS ID (e.g., Truck1)
		trucks[i] = Firetruck{ID: i + 1, X: center, Y: center}
		trucks[i].StartConnection(truckID) // <-- Pass the unique ID
	}
	g[center][center].HasTruck = true
	return trucks
}

// Firetruck movement logic

func (t *Firetruck) Move(g Grid) {
	// Skip movement if truck is extinguishing
	if g[t.X][t.Y].FireIntensity > 0 {
		return
	}

	targetX, targetY := -1, -1
	minDist := math.MaxFloat64

	// 🔥 Search for visible fires
	for i := 0; i < GridSize; i++ {
		for j := 0; j < GridSize; j++ {
			intensity := g[i][j].FireIntensity
			if intensity > 0 {
				// Calculate visibility range
				var visRange int
				switch {
				case intensity <= 5:
					visRange = 1
				case intensity <= 10:
					visRange = 2
				default:
					visRange = (intensity + 4) % 5
					if visRange == 0 {
						visRange = 1
					}
				}

				// Check if in same row or column and within visible distance
				if (i == t.X && int(math.Abs(float64(j-t.Y))) <= visRange) ||
					(j == t.Y && int(math.Abs(float64(i-t.X))) <= visRange) {
					dist := math.Abs(float64(i-t.X)) + math.Abs(float64(j-t.Y))
					if dist < minDist {
						minDist = dist
						targetX, targetY = i, j
					}
				}
			}
		}
	}

	// 🚒 Move toward visible fire if found
	g[t.X][t.Y].HasTruck = false
	if targetX != -1 {
		if targetX < t.X {
			t.X--
		} else if targetX > t.X {
			t.X++
		} else if targetY < t.Y {
			t.Y--
		} else if targetY > t.Y {
			t.Y++
		}
	} else {
		// No visible fire → random wandering
		directions := []string{"N", "S", "E", "W"}
		dir := directions[rand.Intn(len(directions))]
		switch dir {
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
	}
	g[t.X][t.Y].HasTruck = true
}

// Fire extinguishing + communication
func (t *Firetruck) ExtinguishFire(g Grid, ws *WaterSupply) string {
	cell := &g[t.X][t.Y]
	if cell.FireIntensity > 0 {
		waterNeeded := cell.FireIntensity
		waterGiven := ws.RequestWater(waterNeeded)
		cell.FireIntensity -= waterGiven
		if cell.FireIntensity < 0 {
			cell.FireIntensity = 0
		}
		if waterGiven > 0 {
			return fmt.Sprintf("Fire_%d_%d intensity %d", t.X, t.Y, cell.FireIntensity)
		}
	}
	return ""
}

// Refactored: TCP connection setup to use NATS and TruckID
func (t *Firetruck) StartConnection(truckID string) { // <-- Accept truckID
	t.MsgChan = make(chan string)
	go func() {
		// Pass the unique NATS truck ID to StartTruck
		err := network.StartTruck(truckID, t.MsgChan)
		if err != nil {
			fmt.Println("❌ Truck", truckID, "connection error:", err) // Use the truck ID
		}
	}()
}
