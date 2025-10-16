package network

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
)

// WaterRequest is the message format that trucks send to the pump when they want to use water
type WaterRequest struct {
	TruckID   string `json:"truckId"`   	// Which truck is asking (e.g., "Truck1")
	Lamport   int    `json:"lamport"`   	// The truck's logical timestamp
	MessageID string `json:"messageId"` 	// A unique ID for this specific request
}

// PumpResponse is what the pump sends back to trucks
type PumpResponse struct {
	Msg     string `json:"msg"`     	// A text message (like "Request processed")
	Lamport int    `json:"lamport"` 	// The pump's logical timestamp
	Granted bool   `json:"granted"` 	// true = you can use water now, false = wait in queue
}

// Pump is the "brain" that manages the shared water supply
// It keeps track of who's waiting and who's using water
type Pump struct {
	clock        *Lamport         		// The pump's own Lamport clock
	requestQueue []WaterRequest   		// List of trucks waiting for water (sorted by timestamp)
	currentUser  string           		// The truck ID that's currently using water (empty "" means nobody)
	mu           sync.Mutex       		// A lock to prevent two functions from changing the queue at the same time
	nc           *nats.Conn       		// The NATS connection (so we can send messages)
}

// NewPump creates a new pump with an empty queue and no current user
func NewPump() *Pump {
	return &Pump{
		clock:        NewLamport(),      // Create a new Lamport clock starting at 0
		requestQueue: []WaterRequest{},  // Start with empty queue (no one waiting)
		currentUser:  "",                // Nobody using water yet
	}
}

func (p *Pump) handleWaterRequest(m *nats.Msg) {
	// Step 1: Parse the incoming message from JSON into a WaterRequest struct
	var req WaterRequest
	if err := json.Unmarshal(m.Data, &req); err != nil {
		return // If we can't parse it, just ignore this message
	}

	// Step 2: Update our Lamport clock because we RECEIVED a message
	// (Lamport rule: when you receive, take max of your time and their time, then add 1)
	p.clock.TickRecv(req.Lamport)
	
	// Step 3: Print so we can see what's happening
	fmt.Printf("💧 Received request from %s (L=%d)\n", req.TruckID, req.Lamport)

	// Step 4: LOCK! From here until Unlock(), no other function can change the queue
	// This is critical because multiple trucks might send requests at the same time
	p.mu.Lock()
	
	// Step 5: Add this request to the END of our queue
	p.requestQueue = append(p.requestQueue, req)
	
	// Step 6: Sort the queue by Lamport timestamp (smallest/earliest first)
	// This ensures FAIRNESS - whoever asked first (logically) goes first
	sort.Slice(p.requestQueue, func(i, j int) bool {
		// If two requests have the same timestamp, sort alphabetically by truck ID
		if p.requestQueue[i].Lamport == p.requestQueue[j].Lamport {
			return p.requestQueue[i].TruckID < p.requestQueue[j].TruckID
		}
		// Otherwise, sort by timestamp (smaller = earlier = first)
		return p.requestQueue[i].Lamport < p.requestQueue[j].Lamport
	})

	// Step 7: Decide if this truck can use water RIGHT NOW
	granted := false
	// Two conditions must be true:
	// 1. Nobody is currently using water (currentUser == "")
	// 2. This truck is first in the sorted queue
	if p.currentUser == "" && p.requestQueue[0].TruckID == req.TruckID {
	granted = true
	p.currentUser = req.TruckID
	p.requestQueue = p.requestQueue[1:]
	fmt.Printf("✅ ACCEPTED: %s | L=%d | Time=%s\n", req.TruckID, req.Lamport, time.Now().Format("15:04:05"))
	} else {
	fmt.Printf("❌ DENIED: %s | L=%d | Time=%s | Reason: %s\n", req.TruckID, req.Lamport, time.Now().Format("15:04:05"), 
		func() string { if p.currentUser != "" { return "water in use" } else { return "earlier request ahead" } }())
	}
	
	// Step 8: UNLOCK! Other functions can now access the queue
	p.mu.Unlock()

	// Step 9: Increase our clock because we're about to SEND a message
	responseTime := p.clock.TickSend()
	
	// Step 10: Create the response message
	response := PumpResponse{
		Msg:     "Request processed",
		Lamport: responseTime, // Include our current timestamp
		Granted: granted,      // Tell them if they got water or not
	}

	// Step 11: Convert response to JSON and send it back to the truck
	responseData, _ := json.Marshal(response)
	m.Respond(responseData) // This sends the response back through NATS
}


func (p *Pump) handleWaterRelease(m *nats.Msg) {
	// Step 1: Parse the release message (which truck is done?)
	var release struct {
		TruckID string `json:"truckId"`
		Lamport int    `json:"lamport"`
	}
	
	if err := json.Unmarshal(m.Data, &release); err != nil {
		return // Can't parse? Ignore it
	}

	// Step 2: Update our clock (we RECEIVED a message)
	p.clock.TickRecv(release.Lamport)
	
	// Step 3: Print so we can see what's happening
	fmt.Printf("💧 %s released water (L=%d)\n", release.TruckID, release.Lamport)

	// Step 4: LOCK! We're about to change who's using water
	p.mu.Lock()
	
	// Step 5: Check if this truck was actually the current user
	if p.currentUser == release.TruckID {
		p.currentUser = "" // Mark water as free (nobody using it)
		
		// Step 6: Is anyone waiting in the queue?
		if len(p.requestQueue) > 0 {
			// Yes! Give water to the first person in queue
			next := p.requestQueue[0]        // Get the first truck in queue
			p.requestQueue = p.requestQueue[1:] // Remove them from queue
			p.currentUser = next.TruckID     // They're now the current user
			
			fmt.Printf("✅ ACCEPTED (from queue): %s | L=%d | Time=%s\n", next.TruckID, next.Lamport, time.Now().Format("15:04:05"))
			
			// Step 7: Send a notification to that truck saying "your turn!"
			// We use a personal channel for each truck: "water_grant.Truck1", etc.
			responseTime := p.clock.TickSend()
			notification := PumpResponse{
				Msg:     "Water granted",
				Lamport: responseTime,
				Granted: true,
			}
			notifData, _ := json.Marshal(notification)
			// Publish to their personal channel so they know to proceed
			p.nc.Publish(fmt.Sprintf("water_grant.%s", next.TruckID), notifData)
		}
	}
	
	// Step 8: UNLOCK!
	p.mu.Unlock()

	// Step 9: Send acknowledgment back to the truck that released
	responseTime := p.clock.TickSend()
	ack := PumpResponse{
		Msg:     "Release acknowledged",
		Lamport: responseTime,
	}
	ackData, _ := json.Marshal(ack)
	m.Respond(ackData)
}

// StartPumpServer starts a NATS server and listens for water requests with mutual exclusion
func StartPumpServer() error {
	// Connect to the NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close()

	// Create pump instance with Lamport clock and empty queue
	pump := NewPump()
	pump.nc = nc

	// Subscribe to water requests (trucks asking for water)
	_, err = nc.Subscribe("water_request", func(m *nats.Msg) {
		pump.handleWaterRequest(m)
	})
	if err != nil {
		log.Fatal(err)
	}

	// Subscribe to release messages (trucks saying they're done with water)
	_, err = nc.Subscribe("water_release", func(m *nats.Msg) {
		pump.handleWaterRelease(m)
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("💧 Pump server started with mutual exclusion")
	
	// Block forever to keep server running
	select {}
}