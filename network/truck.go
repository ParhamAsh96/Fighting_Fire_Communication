package network

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync" // <-- ADDED: For dynamic truck list protection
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

// NEW: Registration Message structure
type RegistrationMessage struct {
	TruckID string `json:"truckId"`
	Lamport int    `json:"lamport"`
}

// ---------------------------
// StartTruck — decentralised fire truck node (UPDATED)
// ---------------------------

func StartTruck(truckID string, msgChan chan string) error {
	// Truck-level decentralised state
	var requesting bool
	var deferredReplies []string

	// --- UPDATED: Dynamic Truck List and Mutex ---
	knownTrucksMap := make(map[string]struct{})
	var trucksMu sync.Mutex
	knownTrucksMap[truckID] = struct{}{} // Add self
	// --- NEW: Channel to signal a reply has arrived ---
	replySignal := make(chan struct{}, 8)

	// Connect to NATS server
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %v", err)
	}
	defer nc.Close()

	clock := NewLamport()

	// ---------------------------
	// Truck Registration (NEW)
	// ---------------------------

	// 1. Send registration (Announcement)
	ts := clock.TickSend()
	reg := RegistrationMessage{TruckID: truckID, Lamport: ts}
	data, _ := json.Marshal(reg)
	nc.Publish("truck_registrations", data)
	fmt.Printf("[%s] 📣 Announcing presence (L=%d)\n", truckID, ts)

	// 2. Subscribe to incoming registrations
	nc.Subscribe("truck_registrations", func(m *nats.Msg) {
		var regMsg RegistrationMessage
		json.Unmarshal(m.Data, &regMsg)
		if regMsg.TruckID == truckID {
			return
		}
		clock.TickRecv(regMsg.Lamport)

		trucksMu.Lock()
		if _, exists := knownTrucksMap[regMsg.TruckID]; !exists {
			knownTrucksMap[regMsg.TruckID] = struct{}{}
			fmt.Printf("[%s] 🤝 Discovered new truck: %s. Total active: %d\n", truckID, regMsg.TruckID, len(knownTrucksMap))
		}
		trucksMu.Unlock()
	})

	// ---------------------------
	// Mutual exclusion messaging
	// ---------------------------

	// Handle incoming water requests from other trucks (No change in logic)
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

	// Handle replies from other trucks (UPDATED to use channel signal)
	nc.Subscribe("truck_replies", func(m *nats.Msg) {
		var rep ReplyMessage
		json.Unmarshal(m.Data, &rep)
		if rep.TruckID == truckID {
			return
		}
		// --- Signal on the channel ---
		select {
		case replySignal <- struct{}{}:
		default:
		}
	})

	// ---------------------------
	// Fire updates (No change in logic)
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
	// Outgoing action handler (UPDATED to use dynamic list snapshot)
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
				// --- Get a dynamic snapshot of active trucks ---
				trucksMu.Lock()
				currentKnownTrucks := make([]string, 0, len(knownTrucksMap))
				for id := range knownTrucksMap {
					currentKnownTrucks = append(currentKnownTrucks, id)
				}
				trucksMu.Unlock()
				// --------------------------------------------------

				// Decentralised coordination: request & release water
				requestWaterWithMutex(
					nc, truckID, clock, msgChan, fireID,
					currentKnownTrucks, &requesting, &deferredReplies, replySignal,
				)
			} else {
				sendStatusUpdate(nc, truckID, clock, action, raw)
			}
		}
	}()

	select {} // keep the truck alive
}

// ---------------------------
// Mutual exclusion algorithm (UPDATED with Timeout and Majority Rule)
// ---------------------------

func requestWaterWithMutex(
	nc *nats.Conn,
	truckID string,
	clock *Lamport,
	msgChan chan string,
	fireID string,
	knownTrucks []string, // Snapshot of currently known trucks
	requesting *bool,
	deferredReplies *[]string,
	replySignal chan struct{},
) bool {
	// Drain the reply channel of any stale signals
	for len(replySignal) > 0 {
		<-replySignal
	}

	*requesting = true

	// Total expected replies is the number of OTHER trucks
	expectedReplies := len(knownTrucks) - 1
	if expectedReplies < 0 {
		expectedReplies = 0
	}

	ts := clock.TickSend()

	req := RequestMessage{TruckID: truckID, Lamport: ts}
	data, _ := json.Marshal(req)
	nc.Publish("truck_requests", data)
	fmt.Printf("[%s] 📨 Sent water request (L=%d). Expecting %d replies.\n", truckID, ts, expectedReplies)

	// Initialize variables before any goto
	repliesReceived := 0
	timeout := 3 * time.Second

	// If only one truck is active, enter immediately
	if expectedReplies == 0 {
		goto criticalSection
	}

	// --- Wait for replies with a timeout (Robustness) ---
	for repliesReceived < expectedReplies {
		select {
		case <-replySignal:
			// A reply arrived successfully
			repliesReceived++
		case <-time.After(timeout):
			// TIMEOUT! A truck failed or is delayed.
			fmt.Printf("[%s] ⚠️ Timeout: Only received %d/%d replies. Testing Majority Rule.\n",
				truckID, repliesReceived, expectedReplies)

			// Robustness Policy: Check for Majority (N/2 + 1 replies)
			// repliesReceived * 2 > expectedReplies means majority of peers replied.
			if repliesReceived*2 > expectedReplies {
				fmt.Printf("[%s] ⏩ Majority received (%d/%d). Breaking wait to proceed.\n", truckID, repliesReceived, expectedReplies)
				goto criticalSection
			}

			// If not a majority, we fail to acquire the resource.
			fmt.Printf("[%s] ❌ Failed to acquire water access. Not enough replies received.\n", truckID)
			*requesting = false
			return false
		}
	}

criticalSection:
	fmt.Printf("[%s] 💧 Entering critical section (water granted)\n", truckID)

	// Simulate water use and advance Lamport time
	waterUseTime := 1
	time.Sleep(time.Duration(waterUseTime) * time.Second)
	clock.AdvanceTime(waterUseTime) // Use the new method to reflect time spent

	*requesting = false

	// Process deferred replies and release
	for _, deferredTruckID := range *deferredReplies {
		rep := ReplyMessage{TruckID: truckID}
		data, _ := json.Marshal(rep)
		nc.Publish("truck_replies", data)
		fmt.Printf("[%s] Replied to deferred request from %s\n", truckID, deferredTruckID)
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
// Support functions (No change needed)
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
