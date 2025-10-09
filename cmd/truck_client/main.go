package main

import (
	"bufio"
	"encoding/json" // JSON encode/decode for messages
	"flag"
	"fmt" // formatted print
	"io"
	"log" // logging with timestamps
	"net" // TCP networking (Dial to connect to server)
	"time"
)

// Every message is a single JSON object followed by a newline ('\n').
type Message struct {
	Type      string    `json:"type"`                // e.g., "status", "water_req", "ack"
	From      string    `json:"from"`                // sender id (e.g., "T1")
	Step      int       `json:"step,omitempty"`      // optional simulation step
	X         int       `json:"x,omitempty"`         // optional position X (for status)
	Y         int       `json:"y,omitempty"`         // optional position Y (for status)
	Intensity int       `json:"intensity,omitempty"` // optional fire intensity (not used now)
	Text      string    `json:"text,omitempty"`      // optional free text
	TS        time.Time `json:"ts,omitempty"`        // send time (wall clock)
}

func sendJSON(w *bufio.Writer, m Message) error {
	b, err := json.Marshal(m) // struct -> JSON bytes
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b) // write JSON + newline (line-delimited)
	return err
}

func main() {
	// --- 1) Parse command-line flags: client id, server host/port ---
	id := flag.String("id", "T1", "truck id")
	host := flag.String("host", "127.0.0.1", "server host")
	port := flag.Int("port", 9000, "server port")
	flag.Parse()

	addr := fmt.Sprintf("%s:%d", *host, *port)

	// --- 2) Connect to the TCP server, retry until success (simple backoff) ---
	var conn net.Conn
	var err error
	for {
		conn, err = net.Dial("tcp", addr)
		if err != nil {
			log.Printf("[%s] connect to %s failed: %v (retrying in 1s)", *id, addr, err)
			time.Sleep(1 * time.Second) // backoff before retry
			continue
		}
		break
	}
	defer conn.Close()
	log.Printf("[%s] connected to %s", *id, addr)

	// --- 3) Create buffered reader/writer for this connection
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	// --- 4) Goroutine to continuously read ACKs (or any messages) from server
	go func() {
		for {
			line, err := reader.ReadString('\n') // read one JSON line
			if err != nil {
				if err == io.EOF {
					log.Printf("[%s] server closed the connection", *id)
				} else {
					log.Printf("[%s] read error: %v", *id, err)
				}
				return // stop receiving
			}

			var ack Message
			if err := json.Unmarshal([]byte(line), &ack); err != nil {
				log.Printf("[%s] invalid JSON from server: %q", *id, line)
				continue
			}
			log.Printf("[%s] recv ack: type=%s from=%s step=%d text=%q",
				*id, ack.Type, ack.From, ack.Step, ack.Text)
		}
	}()

	// --- 5) Periodic senders: status every 2s, water_req every 5s
	step := 0
	statusTicker := time.NewTicker(2 * time.Second)
	waterTicker := time.NewTicker(5 * time.Second)
	defer statusTicker.Stop()
	defer waterTicker.Stop()

	for {
		select {
		case <-statusTicker.C:
			// Simulate position changes
			step++
			msg := Message{
				Type: "status",
				From: *id,
				Step: step,
				X:    10 + step%3, // pretend we move a little on X
				Y:    10,          // fixed Y in this demo
				Text: "truck status update",
				TS:   time.Now().UTC(),
			}
			if err := sendJSON(writer, msg); err != nil {
				log.Printf("[%s] send status error: %v", *id, err)
				return
			}
			if err := writer.Flush(); err != nil {
				log.Printf("[%s] flush error: %v", *id, err)
				return
			}
			log.Printf("[%s] sent status (step=%d, pos=(%d,%d))", *id, step, msg.X, msg.Y)

		case <-waterTicker.C:
			// Send a simple water request (no Lamport yet)
			req := Message{
				Type: "water_req",
				From: *id,
				Step: step,
				Text: "requesting shared water",
				TS:   time.Now().UTC(),
			}
			if err := sendJSON(writer, req); err != nil {
				log.Printf("[%s] send water_req error: %v", *id, err)
				return
			}
			if err := writer.Flush(); err != nil {
				log.Printf("[%s] flush error: %v", *id, err)
				return
			}
			log.Printf("[%s] sent water_req (step=%d)", *id, step)
		}
	}
}
