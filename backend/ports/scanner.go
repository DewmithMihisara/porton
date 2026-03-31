// Package ports handles port availability detection and free-port selection.
package ports

import (
	"fmt"
	"net"
)

// IsPortInUse checks whether a given TCP port is already bound on localhost.
// It attempts to open a listener on that port; if it fails, the port is in use.
// This approach works on Windows, macOS, and Linux without any OS-specific calls.
func IsPortInUse(port int) bool {
	address := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", address)
	if err != nil {
		// Could not bind → port is occupied
		return true
	}
	// Successfully bound → port is free; release it immediately
	ln.Close()
	return false
}

// GetFreePort scans the inclusive range [start, end] and returns the first
// port that is not currently in use.
// Returns an error if no free port is found within the range.
func GetFreePort(start, end int) (int, error) {
	for port := start; port <= end; port++ {
		if !IsPortInUse(port) {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free port found in range %d–%d", start, end)
}
