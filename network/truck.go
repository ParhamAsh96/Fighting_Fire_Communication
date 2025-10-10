package network

import (
    "bufio"
    "fmt"
    "net"
    "time"
)

// StartTruck connects to the pump and sends messages
func StartTruck(pumpAddress string) error {
    conn, err := net.Dial("tcp", pumpAddress)
    if err != nil {
        return fmt.Errorf("failed to connect: %v", err)
    }
    defer conn.Close()

    fmt.Println("🚒 Truck connected to pump at", pumpAddress)

    go func() {
        scanner := bufio.NewScanner(conn)
        for scanner.Scan() {
            fmt.Println("📥 From pump:", scanner.Text())
        }
    }()

    for i := 0; i < 5; i++ {
        msg := fmt.Sprintf("firetruck report %d\n", i+1)
        conn.Write([]byte(msg))
        time.Sleep(2 * time.Second)
    }

    return nil
}