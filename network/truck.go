package network

import (
	"encoding/json"
	"fmt"
	"log"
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

	// Subscribe to the "fire_updates" channel to receive fire updates
	nc.Subscribe("fire_updates", func(m *nats.Msg) {
		// Print the received fire update
		fmt.Printf("[%s] Received fire update: %s\n", truckID, string(m.Data))

		// Here, you can add logic for the truck to react (e.g., move toward the fire)
		// Example: Move toward the fire location
	})

	// Send water requests to the "water_request" subject (existing functionality)
for raw := range msgChan {
    // Figure out the kind of action from the text.
    action := "STATUS"
    if len(raw) >= 4 && raw[:4] == "MOVE" {
        action = "MOVE"
    } else if len(raw) >= 10 && raw[:10] == "EXTINGUISH" {
        action = "EXTINGUISH"
    }

    // We are about to SEND → turn the knob +1 and remember the number.
    ts := clock.TickSend()

    // Pack our message with the clock number.
    out := TruckAction{
        TruckID: truckID,
        Action:  action,
        Payload: raw,
        Lamport: ts,
    }

    data, err := json.Marshal(out) // put it in a neat JSON box
    if err != nil {
        log.Printf("[%s] marshal error: %v", truckID, err)
        clock.TickRecv(0) // still count a “receive-like” step
        continue
    }

    // request/reply to the pump (same subject as before)
    resp, err := nc.Request("water_request", data, 2*time.Second)
    if err != nil {
        log.Printf("[%s] request error: %v", truckID, err)
        clock.TickRecv(0)
        continue
    }

    // Try to read remote timestamp (if the pump sent JSON).
    var ack struct {
        Msg     string `json:"msg"`
        Lamport int    `json:"lamport"`
    }
    if err := json.Unmarshal(resp.Data, &ack); err == nil {
        clock.TickRecv(ack.Lamport)
        fmt.Printf("[%s] sent L=%d • recv L'=%d • %s\n", truckID, ts, ack.Lamport, ack.Msg)
    } else {
        clock.TickRecv(0)
        fmt.Printf("[%s] sent L=%d • recv %s\n", truckID, ts, string(resp.Data))
    	}
	}
	return nil
}