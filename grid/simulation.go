package grid

import (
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

	s.Grid.IgniteRandomFires()

	fireReports := make(map[string]bool) // ✅ keep only unique messages

	for i := range s.Trucks {
		s.Trucks[i].Move(s.Grid)
		msg := s.Trucks[i].ExtinguishFire(s.Grid, s.Water)
		if msg != "" {
			fireReports[msg] = true
		}
	}

	s.Grid.SpreadAndGrowFires()
	s.Water.Reset()

	// ✅ Print grid first
	PrintGrid(s.Grid)

	// ✅ Then print unique fire reports (one per location)
	for msg := range fireReports {
		fmt.Printf("[localhost:9000] Received fire update: %s\n", msg)
	}

	s.printSummary()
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
