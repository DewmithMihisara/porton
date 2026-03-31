package ports

import (
	"fmt"
	"sync"
)

const (
	// DefaultPortStart is the lower bound of the managed port range.
	DefaultPortStart = 9000
	// DefaultPortEnd is the upper bound of the managed port range.
	DefaultPortEnd = 9999
)

// PortAllocator hands out the next available port within a fixed range.
// It remembers where it left off so consecutive calls don't re-scan from scratch,
// and it is safe for concurrent use via an internal mutex.
type PortAllocator struct {
	mu      sync.Mutex
	start   int // inclusive lower bound
	end     int // inclusive upper bound
	current int // last port handed out (starts at start-1)
}

// NewPortAllocator creates a PortAllocator for the given [start, end] range.
func NewPortAllocator(start, end int) *PortAllocator {
	return &PortAllocator{
		start:   start,
		end:     end,
		current: start - 1, // Next() will increment before checking
	}
}

// Next returns the next free port in the allocator's range.
// It scans forward from the last allocated port, wrapping around once if needed.
// Returns an error if every port in the range is occupied.
func (a *PortAllocator) Next() (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	total := a.end - a.start + 1

	for i := 0; i < total; i++ {
		a.current++
		// Wrap around to the start of the range
		if a.current > a.end {
			a.current = a.start
		}
		if !IsPortInUse(a.current) {
			return a.current, nil
		}
	}

	return 0, fmt.Errorf("all ports in range %d–%d are in use", a.start, a.end)
}
