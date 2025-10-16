package network

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

type TruckAction struct {
	TruckID string `json:"truckId"`
	Action  string `json:"action"`
	Payload string `json:"payload"`
	Lamport int    `json:"lamport"`
}

// StartTruck listens for fire updates and sends water requests
func StartTruck(truckID string, msgChan <-chan string) error {
	// Connect to NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close()

	clock := NewLamport()

	// Subscribe to fire updates
	_, err = nc.Subscribe("fire_updates", func(m *nats.Msg) {
		var fire FireUpdate
		if err := json.Unmarshal(m.Data, &fire); err != nil {
			fmt.Println("Error parsing fire update:", err)
			return
		}

		// Print one line per fire update
		fmt.Printf("[%s] Received fire update: %s at (%d,%d) intensity %d\n",
			truckID, fire.FireID, fire.X, fire.Y, fire.Intensity)
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to fire_updates: %v", err)
	}

	// Subscribe to personal water grant channel
	_, err = nc.Subscribe(fmt.Sprintf("water_grant.%s", truckID), func(m *nats.Msg) {
		var grant PumpResponse
		if err := json.Unmarshal(m.Data, &grant); err != nil {
			fmt.Println("Error parsing water grant:", err)
			return
		}
		clock.TickRecv(grant.Lamport)
		fmt.Printf("[%s] ✅ Received water grant notification (L=%d)\n", truckID, grant.Lamport)
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to water_grant.%s: %v", truckID, err)
	}

	// Handle outgoing truck actions in a separate goroutine
	go func() {
		for raw := range msgChan {
			action := "STATUS"
			if len(raw) >= 4 && raw[:4] == "MOVE" {
				action = "MOVE"
			} else if len(raw) >= 10 && raw[:10] == "EXTINGUISH" {
				action = "EXTINGUISH"
			}

			if action == "EXTINGUISH" {
				requestWaterWithMutex(nc, truckID, clock)
				// extinguishing work here...
				releaseWater(nc, truckID, clock)
			} else {
				sendStatusUpdate(nc, truckID, clock, action, raw)
			}
		}
	}()

	// Keep the truck running
	select {}
}

func requestWaterWithMutex(nc *nats.Conn, truckID string, clock *Lamport) bool {
	// Step 1: Increase our clock because we're about to SEND a message
	ts := clock.TickSend()
	
	// Step 2: Create the water request with our timestamp
	req := WaterRequest{
		TruckID:   truckID,
		Lamport:   ts, // Our current logical time
		MessageID: fmt.Sprintf("%s-%d", truckID, time.Now().UnixNano()), // Unique ID for this request
	}
	
	// Step 3: Convert to JSON
	data, _ := json.Marshal(req)
	
	// Step 4: Print so we can see what's happening
	fmt.Printf("[%s] Requesting water (L=%d)\n", truckID, ts)
	
	// Step 5: Send request to pump and WAIT for response
	// nc.Request() sends a message and waits for a reply (max 5 seconds)
	resp, err := nc.Request("water_request", data, 5*time.Second)
	if err != nil {
		clock.TickRecv(0) // Still advance our clock even if it failed
		return false      // Request failed
	}
	
	// Step 6: Parse the pump's response
	var pumpResp PumpResponse
	if err := json.Unmarshal(resp.Data, &pumpResp); err != nil {
		clock.TickRecv(0)
		return false
	}
	
	// Step 7: Update our clock (we RECEIVED a message from pump)
	clock.TickRecv(pumpResp.Lamport)
	
	// Step 8: Did we get immediate access?
	if pumpResp.Granted {
		// YES! Water is ours right now!
		fmt.Printf("[%s] Water granted immediately (L=%d)\n", truckID, ts)
		return true
	} else {
		// NO! We're in the queue, must wait for our turn
		fmt.Printf("[%s] Waiting in queue (L=%d)\n", truckID, ts)
		
		// Step 9: Subscribe to our PERSONAL notification channel
		// When it's our turn, pump will send a message to "water_grant.Truck1" (or whatever our ID is)
		sub, _ := nc.SubscribeSync(fmt.Sprintf("water_grant.%s", truckID))
		
		// Step 10: WAIT for that notification (max 10 seconds)
		// This is a BLOCKING call - we stop here until we get the message
		msg, err := sub.NextMsg(10 * time.Second)
		if err != nil {
			return false // Timeout! Something went wrong
		}
		
		// Step 11: We got the notification! Parse it
		var grant PumpResponse
		json.Unmarshal(msg.Data, &grant)
		clock.TickRecv(grant.Lamport) // Update our clock
		
		fmt.Printf("[%s] Water granted from queue\n", truckID)
		return true // Now we can use water!
	}
}

func releaseWater(nc *nats.Conn, truckID string, clock *Lamport) {
	// Step 1: Increase our clock (we're about to SEND)
	ts := clock.TickSend()
	
	// Step 2: Create the release message
	release := struct {
		TruckID string `json:"truckId"`
		Lamport int    `json:"lamport"`
	}{
		TruckID: truckID,
		Lamport: ts, // Our current logical time
	}
	
	// Step 3: Convert to JSON
	data, _ := json.Marshal(release)
	
	// Step 4: Print so we can see what's happening
	fmt.Printf("[%s] Releasing water (L=%d)\n", truckID, ts)
	
	// Step 5: Send the release message to pump
	// We don't really need to wait for response here, but it's good practice
	nc.Request("water_release", data, 2*time.Second)
	
	// Now the pump knows we're done and can give water to the next truck!
}

func sendStatusUpdate(nc *nats.Conn, truckID string, clock *Lamport, action string, payload string) {
	// This is the OLD behavior - just send a status message without mutual exclusion
	// Used for MOVE and STATUS actions that don't need water
	
	// Step 1: Increase clock (SEND event)
	ts := clock.TickSend()
	
	// Step 2: Create the action message
	out := TruckAction{
		TruckID: truckID,
		Action:  action,  // "MOVE" or "STATUS"
		Payload: payload, // The original message text
		Lamport: ts,
	}
	
	// Step 3: Send it to pump
	data, _ := json.Marshal(out)
	resp, err := nc.Request("water_request", data, 2*time.Second)
	if err != nil {
		clock.TickRecv(0)
		return
	}
	
	// Step 4: Update clock with pump's response
	var ack PumpResponse
	if err := json.Unmarshal(resp.Data, &ack); err == nil {
		clock.TickRecv(ack.Lamport)
	}
}