package network

import (
    "bufio"
    "fmt"
    "net"
)

// StartPumpServer runs a TCP server (water pump)
func StartPumpServer(address string) error {
    listener, err := net.Listen("tcp", address)
    if err != nil {
        return fmt.Errorf("failed to start server: %v", err)
    }
    fmt.Println("💧 Pump server running on", address)

    for {
        conn, err := listener.Accept()
        if err != nil {
            fmt.Println("❌ Accept error:", err)
            continue
        }
        go handleConnection(conn)
    }
}

func handleConnection(conn net.Conn) {
    defer conn.Close()
    fmt.Println("🚒 Connected:", conn.RemoteAddr())

    scanner := bufio.NewScanner(conn)
    for scanner.Scan() {
        msg := scanner.Text()
        fmt.Println("📨 Received from truck:", msg)
        conn.Write([]byte("💧 Pump ack: " + msg + "\n"))
    }
    fmt.Println("❎ Disconnected:", conn.RemoteAddr())
}