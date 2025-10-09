package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"  // for TCP networking
	"time" // for timestamps
)

// Each message will be encoded as a single line of JSON.
type Message struct {
	Type      string    `json:"type"`
	From      string    `json:"from"` // who sent the message
	Step      int       `json:"step,omitempty"`
	X         int       `json:"x,omitempty"` // truck position
	Y         int       `json:"y,omitempty"`
	Intensity int       `json:"intensity,omitempty"`
	Text      string    `json:"text,omitempty"` // free text message
	TS        time.Time `json:"ts,omitempty"`   // timestamp of sending
}

func main() {
	//read port from command line
	port := flag.Int("port", 9000, "TCP port to listen on")
	flag.Parse()

	addr := fmt.Sprintf(":%d", *port)

	//Start listening on the given TCP port
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("[server] listen error on %s: %v", addr, err)
	}
	log.Printf("[server] listening on %s ...", addr)

	//Accept  incoming connections in a loop
	for {
		conn, err := ln.Accept() //wait for a connection
		if err != nil {
			log.Printf("[server] accept error: %v", err)
			continue
		}
		go handleConn(conn) //handle the connection in a new goroutine
	}

}

// handleConn handles a single connection from a client
func handleConn(conn net.Conn) {
	defer conn.Close()
	peer := conn.RemoteAddr().String() // get client's IP:port
	log.Printf("[server] new connection from %s", peer)

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	// Loop: read messages from this client until it closes the connection
	for {

		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				// EOF = client closed the connection
				log.Printf("[server] %s closed the connection", peer)
			} else {
				log.Printf("[server] read error from %s: %v", peer, err)
			}
			return // stop handling this client
		}

		// decode the JSON message
		var m Message
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			log.Printf("[server] invalid JSON from %s: %q", peer, line)
			continue
		}

		log.Printf("[server] recv from=%s type=%s step=%d pos=(%d,%d) I=%d text=%q",
			m.From, m.Type, m.Step, m.X, m.Y, m.Intensity, m.Text)
		// send an acknowledgment back to the client (response)
		ack := Message{
			Type: "ack",
			From: "Server",
			Step: m.Step,
			Text: "ok",
			TS:   time.Now().UTC(),
		}

		// send the ack message back to the client as JSON
		if err := sendJSON(writer, ack); err != nil {
			log.Printf("[server] write ack error to %s: %v", peer, err)
			return
		}
		if err := writer.Flush(); err != nil {
			log.Printf("[server] flush error to %s: %v", peer, err)
			return
		}
	}
}

// sendJSON encodes the given message as JSON and writes it to the writer
func sendJSON(w *bufio.Writer, msg Message) error {
	b, err := json.Marshal(msg) // convert struct → JSON []byte
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", b) // write JSON + newline
	return err
}
