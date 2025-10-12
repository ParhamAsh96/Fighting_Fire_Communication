package grid

import (
	"fighting_fire_communication/network" // Import the network package to call PublishFireUpdates
	"fmt"
	"math/rand"
	"time"
)

type Simulation struct {
	Grid    Grid
	Trucks  []Firetruck
	Water   *WaterSupply
	Step    int
	Running bool
	Delay   time.Duration
}

func NewSimulation(numTrucks int, delay time.Duration) *Simulation {
	rand.Seed(time.Now().UnixNano())
	g := InitializeGrid()
	ws := NewWaterSupply()
	trucks := InitializeTrucks(numTrucks, g)

	return &Simulation{
		Grid:   g,
		Trucks: trucks,
		Water:  ws,
		Delay:  delay,
	}
}

func (s *Simulation) StepOnce() {
	fmt.Printf("\n--- Step %d ---\n", s.Step)

	// Ignite random fires
	s.Grid.IgniteRandomFires()

	// Send fire updates for each fire in the grid
	for x := 0; x < GridSize; x++ {
		for y := 0; y < GridSize; y++ {
			if s.Grid[x][y].FireIntensity > 0 {
				// Publish fire update to NATS
				err := network.PublishFireUpdates(x, y, s.Grid[x][y].FireIntensity)
				if err != nil {
					fmt.Println("Error sending fire update:", err)
				}
			}
		}
	}

	// Move trucks randomly and extinguish fires
	directions := []string{"N", "S", "E", "W"}
	for i := range s.Trucks {
		dir := directions[rand.Intn(len(directions))]
		s.Trucks[i].Move(dir, s.Grid)
		s.Trucks[i].ExtinguishFire(s.Grid, s.Water)
	}

	// Spread fires and reset water
	s.Grid.SpreadAndGrowFires()
	s.Water.Reset()

	// Print grid
	PrintGrid(s.Grid)

	s.Step++
}

func (s *Simulation) Run(steps int) {
	for i := 0; i < steps; i++ {
		s.StepOnce()
		s.printSummary()
		time.Sleep(s.Delay)

		// Deploy trucks after first few fires have started
		if i == 5 && len(s.Trucks) == 0 {
			s.Trucks = InitializeTrucks(2, s.Grid)
			fmt.Println("🚒 Firetrucks deployed!")
		}
	}
}

func (s *Simulation) printSummary() {
	fires := 0
	trucksOnFire := 0
	for i := 0; i < GridSize; i++ {
		for j := 0; j < GridSize; j++ {
			cell := s.Grid[i][j]
			if cell.FireIntensity > 0 {
				fires++
				if cell.HasTruck {
					trucksOnFire++
				}
			}
		}
	}
	fmt.Printf("🔥 Fires: %d | 🚒 Trucks on fire: %d | 💧 Water left: %d\n",
		fires, trucksOnFire, s.Water.Remaining)
}
