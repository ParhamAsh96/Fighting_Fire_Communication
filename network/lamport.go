package network

import "sync"

type Lamport struct {
	mu   sync.Mutex
	time int
}

func NewLamport() *Lamport {
	return &Lamport{}
}

func (l *Lamport) TickSend() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.time++
	return l.time
}

func (l *Lamport) TickRecv(remote int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if remote > l.time {
		l.time = remote
	}

	l.time++
	return l.time
}

// NEW: Allows external components to advance the Lamport clock
func (l *Lamport) AdvanceTime(ticks int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.time += ticks
	return l.time
}
