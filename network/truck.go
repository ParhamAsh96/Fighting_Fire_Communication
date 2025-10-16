package network

import (
	"encoding/json"
	"fmt"
	"strings"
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
func StartTruck(truckID string, msgChan chan string) error {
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
		fmt.Printf("[%s] Received fire update: %s intensity %d\n",
			truckID, fire.FireID, fire.Intensity)

		// Automatically send EXTINGUISH command to msgChan
		if msgChan != nil {
			msgChan <- fmt.Sprintf("EXTINGUISH:%s", fire.FireID)
		}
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
			fireID := "unknown"

			if len(raw) >= 4 && raw[:4] == "MOVE" {
				action = "MOVE"
			} else if len(raw) >= 10 && raw[:10] == "EXTINGUISH" {
				action = "EXTINGUISH"
				// Extract fireID from the message
				parts := strings.SplitN(raw, ":", 2)
				if len(parts) == 2 {
					fireID = parts[1]
				}
			}

			if action == "EXTINGUISH" {
				// Request water and send usage messages to msgChan
				requestWaterWithMutex(nc, truckID, clock, msgChan, fireID)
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

func requestWaterWithMutex(nc *nats.Conn, truckID string, clock *Lamport, msgChan chan string, fireID string) bool {
	// Step 1: Increase our clock because we're about to SEND a message
	ts := clock.TickSend()

	// Step 2: Create the water request with our timestamp
	req := WaterRequest{
		TruckID:   truckID,
		Lamport:   ts,                                                   // Our current logical time
		MessageID: fmt.Sprintf("%s-%d", truckID, time.Now().UnixNano()), // Unique ID for this request
	}

	// Step 3: Convert to JSON
	data, _ := json.Marshal(req)

	// Step 4: Print so we can see what's happening
	fmt.Printf("[%s] Requesting water (L=%d)\n", truckID, ts)

	// Step 5: Send request to pump and WAIT for response
	resp, err := nc.Request("water_request", data, 5*time.Second)
	if err != nil {
		clock.TickRecv(0)
		return false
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
		fmt.Printf("[%s] Water granted immediately (L=%d)\n", truckID, ts)
		// Send usage message
		if msgChan != nil {
			msg := fmt.Sprintf("[%s] Used water at (%d,%d) on %s", truckID, 10, 0, fireID)
			msgChan <- msg
		}
		return true
	} else {
		fmt.Printf("[%s] Waiting in queue (L=%d)\n", truckID, ts)
		sub, _ := nc.SubscribeSync(fmt.Sprintf("water_grant.%s", truckID))
		msg, err := sub.NextMsg(10 * time.Second)
		if err != nil {
			return false // Timeout
		}
		var grant PumpResponse
		json.Unmarshal(msg.Data, &grant)
		clock.TickRecv(grant.Lamport)
		fmt.Printf("[%s] Water granted from queue\n", truckID)
		// Send usage message
		if msgChan != nil {
			msg := fmt.Sprintf("[%s] Used water at (%d,%d) on %s", truckID, 10, 0, fireID)
			msgChan <- msg
		}
		return true
	}
}

func releaseWater(nc *nats.Conn, truckID string, clock *Lamport) {
	ts := clock.TickSend()
	release := struct {
		TruckID string `json:"truckId"`
		Lamport int    `json:"lamport"`
	}{
		TruckID: truckID,
		Lamport: ts,
	}
	data, _ := json.Marshal(release)
	fmt.Printf("[%s] Releasing water (L=%d)\n", truckID, ts)
	nc.Request("water_release", data, 2*time.Second)
}

func sendStatusUpdate(nc *nats.Conn, truckID string, clock *Lamport, action string, payload string) {
	ts := clock.TickSend()
	out := TruckAction{
		TruckID: truckID,
		Action:  action,
		Payload: payload,
		Lamport: ts,
	}
	data, _ := json.Marshal(out)
	resp, err := nc.Request("water_request", data, 2*time.Second)
	if err != nil {
		clock.TickRecv(0)
		return
	}
	var ack PumpResponse
	if err := json.Unmarshal(resp.Data, &ack); err == nil {
		clock.TickRecv(ack.Lamport)
	}
}
