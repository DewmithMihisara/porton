// Package apps manages the lifecycle of user-defined local applications.
package apps

import (
	"os/exec"
	"time"
)

// App represents a managed local application process.
// JSON tags are used when serialising the list of apps over the REST API.
type App struct {
	Name      string    `json:"name"`       // human-readable identifier, unique key
	PID       int       `json:"pid"`        // OS process ID assigned after start
	Port      int       `json:"port"`       // port the app was told to listen on
	StartTime time.Time `json:"start_time"` // wall-clock time when the process was launched

	// cmd holds the underlying exec.Cmd so we can kill the process later.
	// It is intentionally unexported — callers use AppManager methods instead.
	cmd *exec.Cmd
}
