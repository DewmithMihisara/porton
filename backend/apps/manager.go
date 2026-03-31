package apps

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/user/porton/utils"
)

// AppManager owns the registry of all running apps and serialises concurrent
// access with a read/write mutex (many readers, one writer at a time).
type AppManager struct {
	mu   sync.RWMutex
	apps map[string]*App // keyed by app name
}

// NewAppManager creates an empty AppManager ready for use.
func NewAppManager() *AppManager {
	return &AppManager{
		apps: make(map[string]*App),
	}
}

// Start launches the given shell command as a new background process,
// registers it under name, and records the assigned port.
//
// command is a plain shell string (e.g. "python -m http.server 9000").
// The caller is responsible for providing a free port and embedding it in
// the command if the application respects a PORT argument.
//
// Returns the newly created App or an error if the process could not start.
func (m *AppManager) Start(name, command string, port int) (*App, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Prevent duplicate names
	if _, exists := m.apps[name]; exists {
		return nil, fmt.Errorf("app %q is already running", name)
	}

	// Split the command string into executable + arguments.
	// On Windows we route through cmd /C so that PATH resolution works the
	// same way it does in a normal terminal.
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		parts := strings.Fields(command)
		cmd = exec.Command(parts[0], parts[1:]...)
	}

	// Start the process in the background (non-blocking).
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start app %q: %w", name, err)
	}

	app := &App{
		Name:      name,
		PID:       cmd.Process.Pid,
		Port:      port,
		StartTime: time.Now(),
		cmd:       cmd,
	}
	m.apps[name] = app

	utils.Infof("started app %q  pid=%d  port=%d", name, app.PID, port)
	return app, nil
}

// Stop terminates the process associated with name and removes it from the
// registry.  It sends an OS-level kill signal, which is cross-platform via
// cmd.Process.Kill().
func (m *AppManager) Stop(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	app, exists := m.apps[name]
	if !exists {
		return fmt.Errorf("app %q not found", name)
	}

	// Kill the process.  On all platforms this sends SIGKILL / TerminateProcess.
	if err := app.cmd.Process.Kill(); err != nil {
		return fmt.Errorf("failed to kill app %q (pid %d): %w", name, app.PID, err)
	}

	// Wait reaps the process so it doesn't become a zombie; ignore the error
	// because it will always be "signal: killed".
	_ = app.cmd.Wait()

	delete(m.apps, name)
	utils.Infof("stopped app %q  pid=%d", name, app.PID)
	return nil
}

// List returns a snapshot of all currently registered apps.
// The slice is safe to read after the call returns — no lock needed.
func (m *AppManager) List() []*App {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*App, 0, len(m.apps))
	for _, app := range m.apps {
		result = append(result, app)
	}
	return result
}

// UsedPorts returns the ports held by all running apps.
func (m *AppManager) UsedPorts() []int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ports := make([]int, 0, len(m.apps))
	for _, app := range m.apps {
		ports = append(ports, app.Port)
	}
	return ports
}
