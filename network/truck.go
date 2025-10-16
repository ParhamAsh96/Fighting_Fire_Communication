package network

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
)

// ---------------------------
// Message structures
// ---------------------------

type TruckAction struct {
	TruckID string `json:"truckId"`
	Action  string `json:"action"`
	Payload string `json:"payload"`
	Lamport int    `json:"lamport"`
}

type RequestMessage struct {
	TruckID string `json:"truckId"`
	Lamport int    `json:"lamport"`
}

type ReplyMessage struct {
	TruckID string `json:"truckId"`
}

// ---------------------------
// StartTruck — decentralised fire truck node
// ---------------------------

func StartTruck(truckID string, msgChan chan string) error {
	// Truck-level decentralised state
	var requesting bool
	var replyCount int
	var deferredReplies []string
	knownTrucks := []string{"Truck1", "Truck2", "Truck3", "Truck4", "Truck5", "Truck6", "Truck7", "Truck8"}

	// Connect to NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close()

	clock := NewLamport()

	// ---------------------------
	// Mutual exclusion messaging
	// ---------------------------

	// Handle incoming water requests from other trucks
	nc.Subscribe("truck_requests", func(m *nats.Msg) {
		var req RequestMessage
		json.Unmarshal(m.Data, &req)
		if req.TruckID == truckID {
			return // ignore own request
		}
		clock.TickRecv(req.Lamport)

		// Reply immediately if we're not requesting or their request is earlier
		if !requesting || req.Lamport < clock.TickSend() {
			reply := ReplyMessage{TruckID: truckID}
			data, _ := json.Marshal(reply)
			nc.Publish("truck_replies", data)
		} else {
			// Otherwise, defer the reply
			deferredReplies = append(deferredReplies, req.TruckID)
		}
	})

	// Handle replies from other trucks
	nc.Subscribe("truck_replies", func(m *nats.Msg) {
		var rep ReplyMessage
		json.Unmarshal(m.Data, &rep)
		if rep.TruckID == truckID {
			return
		}
		replyCount++
	})

	// ---------------------------
	// Fire updates
	// ---------------------------

	_, err = nc.Subscribe("fire_updates", func(m *nats.Msg) {
		var fire FireUpdate
		if err := json.Unmarshal(m.Data, &fire); err != nil {
			fmt.Println("Error parsing fire update:", err)
			return
		}

		fmt.Printf("[%s] Received fire update: %s intensity %d\n",
			truckID, fire.FireID, fire.Intensity)

		// Automatically trigger extinguishing
		if msgChan != nil {
			msgChan <- fmt.Sprintf("EXTINGUISH:%s", fire.FireID)
		}
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to fire_updates: %v", err)
	}

	// ---------------------------
	// Outgoing action handler
	// ---------------------------

	go func() {
		for raw := range msgChan {
			action := "STATUS"
			fireID := "unknown"

			if len(raw) >= 4 && raw[:4] == "MOVE" {
				action = "MOVE"
			} else if len(raw) >= 10 && raw[:10] == "EXTINGUISH" {
				action = "EXTINGUISH"
				parts := strings.SplitN(raw, ":", 2)
				if len(parts) == 2 {
					fireID = parts[1]
				}
			}

			if action == "EXTINGUISH" {
				// Decentralised coordination: request & release water
				requestWaterWithMutex(
					nc, truckID, clock, msgChan, fireID,
					knownTrucks, &requesting, &replyCount, &deferredReplies,
				)
			} else {
				sendStatusUpdate(nc, truckID, clock, action, raw)
			}
		}
	}()

	select {} // keep the truck alive
}

// ---------------------------
// Mutual exclusion algorithm
// ---------------------------

func requestWaterWithMutex(
	nc *nats.Conn,
	truckID string,
	clock *Lamport,
	msgChan chan string,
	fireID string,
	knownTrucks []string,
	requesting *bool,
	replyCount *int,
	deferredReplies *[]string,
) bool {
	*requesting = true
	*replyCount = 0
	ts := clock.TickSend()

	req := RequestMessage{TruckID: truckID, Lamport: ts}
	data, _ := json.Marshal(req)
	nc.Publish("truck_requests", data)
	fmt.Printf("[%s] 📨 Sent water request (L=%d)\n", truckID, ts)

	// Wait for all replies
	for *replyCount < len(knownTrucks)-1 {
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Printf("[%s] 💧 Entering critical section (water granted)\n", truckID)
	time.Sleep(1 * time.Second) // simulate water use

	*requesting = false
	for range *deferredReplies {
		rep := ReplyMessage{TruckID: truckID}
		data, _ := json.Marshal(rep)
		nc.Publish("truck_replies", data)
	}
	*deferredReplies = nil

	if msgChan != nil {
		msg := fmt.Sprintf("[%s] Used water on %s", truckID, fireID)
		msgChan <- msg
	}

	fmt.Printf("[%s] 💧 Released water\n", truckID)
	return true
}

// ---------------------------
// Support functions
// ---------------------------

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
	nc.Publish("water_release", data)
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
	nc.Publish("truck_status", data)
}
