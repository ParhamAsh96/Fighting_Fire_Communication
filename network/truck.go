package network

import (
    "bufio"
    "fmt"
    "net"
)

// StartTruck connects to the pump and sends messages from a channel
func StartTruck(pumpAddress string, msgChan <-chan string) error {
    conn, err := net.Dial("tcp", pumpAddress)
    if err != nil {
        return fmt.Errorf("failed to connect: %v", err)
    }
    defer conn.Close()

    fmt.Println("🚒 Connected to pump at", pumpAddress)

    // Read responses from pump
    go func() {
        scanner := bufio.NewScanner(conn)
        for scanner.Scan() {
            fmt.Println("📥 Pump says:", scanner.Text())
        }
    }()

    // Send outgoing messages
    for msg := range msgChan {
        conn.Write([]byte(msg + "\n"))
    }

    return nil
}